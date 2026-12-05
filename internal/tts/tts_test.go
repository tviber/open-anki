package tts

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

type fakeSynth struct {
	name  string
	mu    sync.Mutex
	calls int
	data  []byte
	err   error
}

func (f *fakeSynth) Name() string { return f.name }

func (f *fakeSynth) CacheIdentity() string {
	if f.name == "" {
		return ""
	}
	return "fake:" + f.name
}

func (f *fakeSynth) Synthesize(context.Context, string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return append([]byte(nil), f.data...), f.err
}

func (f *fakeSynth) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func mp3Bytes() []byte { return []byte{0xff, 0xfb, 0x90, 0x64, 0, 0, 0, 0} }

func TestNormalize(t *testing.T) {
	got, err := Normalize("  こんにちは\n\n世界  ")
	if err != nil {
		t.Fatal(err)
	}
	if got != "こんにちは 世界" {
		t.Fatalf("Normalize = %q", got)
	}
	if _, err := Normalize(" \n\t "); err != ErrEmptyText {
		t.Errorf("empty text error = %v", err)
	}
	long := ""
	for i := 0; i <= MaxTextRunes; i++ {
		long += "あ"
	}
	if _, err := Normalize(long); err != ErrTextLong {
		t.Errorf("long text error = %v", err)
	}
	if _, err := Normalize("a\x00b"); err != ErrBadText {
		t.Errorf("control text error = %v", err)
	}
}

func TestCacheKeyDependsOnTextAndVoice(t *testing.T) {
	s := New(t.TempDir(), &fakeSynth{})
	a := s.cacheKey("こんにちは")
	if a != s.cacheKey("こんにちは") {
		t.Fatal("the same text did not produce the same key")
	}
	if a == s.cacheKey("さようなら") {
		t.Fatal("different text produced the same key")
	}
	s.voice = "ja-JP-KeitaNeural"
	if a == s.cacheKey("こんにちは") {
		t.Fatal("a different voice produced the same key")
	}
	if len(a) != 64 {
		t.Fatalf("cache key length = %d", len(a))
	}
}

func TestAudioUsesCache(t *testing.T) {
	dir := t.TempDir()
	synth := &fakeSynth{data: mp3Bytes()}
	s := New(dir, synth)
	first, key, err := s.Audio(context.Background(), "かな")
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(mp3Bytes()) {
		t.Fatalf("audio = %v", first)
	}
	if _, err := os.Stat(filepath.Join(dir, key+".mp3")); err != nil {
		t.Fatalf("cache file: %v", err)
	}
	second, gotKey, err := s.Audio(context.Background(), " かな ")
	if err != nil {
		t.Fatal(err)
	}
	if gotKey != key || string(second) != string(first) {
		t.Fatalf("cache hit mismatch: key %q vs %q", gotKey, key)
	}
	if synth.count() != 1 {
		t.Fatalf("synthesizer called %d times", synth.count())
	}
}

func TestAudioRejectsAConfiguredFailureAndKeepsNoCache(t *testing.T) {
	dir := t.TempDir()
	s := New(dir, &fakeSynth{err: context.DeadlineExceeded})
	if _, key, err := s.Audio(context.Background(), "かな"); err == nil {
		t.Fatal("failure was not reported")
	} else if _, statErr := os.Stat(filepath.Join(dir, key+".mp3")); !os.IsNotExist(statErr) {
		t.Fatalf("failed audio was cached: %v", statErr)
	}
}

func TestShippedAudioPlaysWithoutNetwork(t *testing.T) {
	service := New(t.TempDir(), NewFallback(NewEdge(), NewBaidu(), NewGoogle()))
	key := service.cacheKey("こんにちは")
	if _, err := fs.Stat(seedFS, "seed/"+key+".mp3"); err != nil {
		t.Fatalf("shipped audio for こんにちは is missing; run go run ./tools/ttsgen: %v", err)
	}

	data, gotKey, err := service.Audio(context.Background(), "こんにちは")
	if err != nil {
		t.Fatal(err)
	}
	if gotKey != key || len(data) == 0 || !looksLikeMP3(data) {
		t.Fatalf("shipped audio = %d bytes, key %q; want MP3 under key %q", len(data), gotKey, key)
	}
	if entries, err := os.ReadDir(service.dir); err == nil && len(entries) != 0 {
		t.Fatalf("reading the shipped audio wrote %d files into the cache", len(entries))
	}
}

func TestSecMSGECFormatAndWindow(t *testing.T) {
	now := mustTime(t, 1_700_000_100)
	a := secMSGEC(now)
	b := secMSGEC(now.Add(299 * time.Second))
	c := secMSGEC(now.Add(300 * time.Second))
	if len(a) != 81 || a[16] != '-' {
		t.Fatalf("unexpected token shape %q", a)
	}
	if a != b {
		t.Fatal("token changed within one five-minute window")
	}
	if a == c {
		t.Fatal("token did not change at the next window")
	}
	const want = "0919602B5750900A-EC9DD394F23CB5635CF62A0E8E24136DCD32B26D10C543B10082E482D7516397"
	if a != want {
		t.Fatalf("token = %q, want official edge-tts vector %q", a, want)
	}
}

func mustTime(t *testing.T, unix int64) time.Time {
	t.Helper()
	return time.Unix(unix, 0).UTC()
}
