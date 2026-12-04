package tts

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFallbackUsesNextProvider(t *testing.T) {
	first := &fakeSynth{name: "edge", err: errors.New("edge unavailable")}
	second := &fakeSynth{name: "baidu", data: mp3Bytes()}
	chain := NewFallback(first, second)

	data, err := chain.Synthesize(context.Background(), "こんにちは")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(mp3Bytes()) {
		t.Fatalf("audio = %v", data)
	}
	if first.count() != 1 || second.count() != 1 {
		t.Fatalf("calls = %d, %d", first.count(), second.count())
	}
	if !strings.Contains(chain.CacheIdentity(), "fallback(") ||
		!strings.Contains(chain.CacheIdentity(), "edge") {
		t.Fatalf("cache identity = %q", chain.CacheIdentity())
	}
}

func TestFallbackReportsAllFailures(t *testing.T) {
	chain := NewFallback(
		&fakeSynth{err: errors.New("edge down")},
		&fakeSynth{err: errors.New("baidu down")},
	)
	if _, err := chain.Synthesize(context.Background(), "かな"); err == nil {
		t.Fatal("all-provider failure was not reported")
	} else if !strings.Contains(err.Error(), "baidu down") {
		t.Fatalf("error = %v", err)
	}
}

func TestHTTPProviderEncodesTextAndAcceptsMP3(t *testing.T) {
	type requestDetails struct {
		query     url.Values
		userAgent string
		referer   string
	}
	got := make(chan requestDetails, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- requestDetails{
			query:     r.URL.Query(),
			userAgent: r.Header.Get("User-Agent"),
			referer:   r.Header.Get("Referer"),
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write(mp3Bytes())
	}))
	defer srv.Close()

	provider := NewBaidu()
	provider.Endpoint = srv.URL
	provider.Client = srv.Client()
	data, err := provider.Synthesize(context.Background(), " こんにちは ")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(mp3Bytes()) {
		t.Fatalf("audio = %v", data)
	}
	details := <-got
	if details.query.Get("text") != "こんにちは" || details.query.Get("lan") != "jp" ||
		details.query.Get("spd") != "3" || details.query.Get("source") != "web" {
		t.Fatalf("query = %v", details.query)
	}
	if details.userAgent == "" || details.referer != "https://fanyi.baidu.com/" {
		t.Fatalf("headers: user-agent=%q referer=%q", details.userAgent, details.referer)
	}
}

func TestHTTPProviderRejectsNonMP3(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>not audio</html>"))
	}))
	defer srv.Close()

	provider := NewGoogle()
	provider.Endpoint = srv.URL
	provider.Client = srv.Client()
	if _, err := provider.Synthesize(context.Background(), "かな"); err == nil {
		t.Fatal("non-MP3 response was accepted")
	}
}

func TestCacheKeyIncludesProviderChain(t *testing.T) {
	edgeOnly := New(t.TempDir(), NewEdge())
	fallback := New(t.TempDir(), NewFallback(NewEdge(), NewBaidu(), NewGoogle()))
	if edgeOnly.cacheKey("こんにちは") == fallback.cacheKey("こんにちは") {
		t.Fatal("different providers produced the same cache key")
	}
}

func TestServiceCachesFallbackResult(t *testing.T) {
	first := &fakeSynth{name: "edge", err: errors.New("edge unavailable")}
	second := &fakeSynth{name: "baidu", data: mp3Bytes()}
	dir := t.TempDir()
	service := New(dir, NewFallback(first, second))

	firstAudio, key, err := service.Audio(context.Background(), "こんにちは")
	if err != nil {
		t.Fatal(err)
	}
	secondAudio, secondKey, err := service.Audio(context.Background(), "こんにちは")
	if err != nil {
		t.Fatal(err)
	}
	if key != secondKey || string(firstAudio) != string(secondAudio) {
		t.Fatal("fallback audio was not served consistently from cache")
	}
	if first.count() != 1 || second.count() != 1 {
		t.Fatalf("provider calls = %d, %d", first.count(), second.count())
	}
	if _, err := os.Stat(filepath.Join(dir, key+".mp3")); err != nil {
		t.Fatalf("cache file: %v", err)
	}
}
