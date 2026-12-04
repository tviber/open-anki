// Package tts turns short Japanese text into speech and keeps the audio on
// disk, so a pronunciation is downloaded once and plays offline afterwards.
package tts

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
)

const (
	// MaxTextRunes keeps a hover request to one useful phrase and keeps the
	// WebSocket request small. The page marks short text runs, not documents.
	MaxTextRunes = 300
	// MaxTextBytes is a second guard for unusually wide Unicode input.
	MaxTextBytes = 2048

	maxAudioBytes = 8 << 20
	cacheFormat   = "openanki-tts-v2"
)

var (
	ErrEmptyText = errors.New("tts: text is empty")
	ErrTextLong  = errors.New("tts: text is too long")
	ErrBadText   = errors.New("tts: text contains unsupported characters")
)

// Synthesizer is the network half of the service, separated so cache and HTTP
// behavior can be tested without a network.
type Synthesizer interface {
	Synthesize(ctx context.Context, text string) ([]byte, error)
}

// Service caches MP3 audio by text and voice settings. It never opens a
// network connection until a cache miss asks its Synthesizer to do so.
type Service struct {
	dir      string
	synth    Synthesizer
	identity string
	voice    string
	rate     string
	pitch    string

	mu      sync.Mutex
	pending map[string]*pending
}

type pending struct {
	done chan struct{}
	err  error
}

// New returns a service that stores MP3 files in dir. A nil synthesizer is
// allowed so the app can still start; cache hits keep working, while a cache
// miss reports that speech is unavailable.
func New(dir string, synth Synthesizer) *Service {
	s := &Service{
		dir:      dir,
		synth:    synth,
		identity: synthesizerIdentity(synth),
		voice:    DefaultVoice,
		rate:     "+0%",
		pitch:    "+0Hz",
		pending:  make(map[string]*pending),
	}
	if edge, ok := synth.(*Edge); ok {
		if edge.Voice != "" {
			s.voice = edge.Voice
		}
		if edge.Rate != "" {
			s.rate = edge.Rate
		}
		if edge.Pitch != "" {
			s.pitch = edge.Pitch
		}
	}
	return s
}

// Normalize validates text and collapses whitespace. It deliberately rejects
// empty input and XML control characters before anything reaches Edge TTS.
func Normalize(raw string) (string, error) {
	text := strings.Join(strings.Fields(raw), " ")
	if text == "" {
		return "", ErrEmptyText
	}
	if utf8.RuneCountInString(text) > MaxTextRunes || len(text) > MaxTextBytes {
		return "", ErrTextLong
	}
	for _, r := range text {
		if (r < 0x20 && r != '\t') || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
			return "", ErrBadText
		}
		if r == utf8.RuneError {
			return "", ErrBadText
		}
	}
	return text, nil
}

// Audio returns the MP3 for text, reading the cache first. The returned key
// names the cached file and is also safe to use as the player's memory key.
func (s *Service) Audio(ctx context.Context, text string) ([]byte, string, error) {
	text, err := Normalize(text)
	if err != nil {
		return nil, "", err
	}
	key := s.cacheKey(text)

	for {
		data, ok, err := s.readCache(key)
		if err != nil {
			return nil, key, err
		}
		if ok {
			return data, key, nil
		}

		s.mu.Lock()
		wait := s.pending[key]
		if wait == nil {
			wait = &pending{done: make(chan struct{})}
			s.pending[key] = wait
			s.mu.Unlock()

			data, err := s.synthesize(ctx, key, text)
			s.mu.Lock()
			wait.err = err
			delete(s.pending, key)
			close(wait.done)
			s.mu.Unlock()
			if err != nil {
				return nil, key, err
			}
			return data, key, nil
		}
		s.mu.Unlock()

		select {
		case <-wait.done:
			s.mu.Lock()
			err := wait.err
			s.mu.Unlock()
			if err != nil {
				return nil, key, err
			}
			// Another request filled the cache while this one waited.
			continue
		case <-ctx.Done():
			return nil, key, ctx.Err()
		}
	}
}

func (s *Service) synthesize(ctx context.Context, key, text string) ([]byte, error) {
	if s.synth == nil {
		return nil, errors.New("tts: speech synthesis is unavailable")
	}
	data, err := s.synth.Synthesize(ctx, text)
	if err != nil {
		return nil, fmt.Errorf("tts: synthesize: %w", err)
	}
	if len(data) == 0 || len(data) > maxAudioBytes {
		return nil, errors.New("tts: synthesizer returned no usable MP3 audio")
	}
	if !looksLikeMP3(data) {
		return nil, errors.New("tts: synthesizer returned data that is not MP3 audio")
	}
	if err := s.writeCache(key, data); err != nil {
		return nil, err
	}
	return data, nil
}

func (s *Service) cacheKey(text string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{
		cacheFormat, s.identity, s.voice, s.rate, s.pitch, OutputFormat, text,
	}, "\x00")))
	return hex.EncodeToString(sum[:])
}

type identifiedSynthesizer interface {
	CacheIdentity() string
}

func synthesizerIdentity(synth Synthesizer) string {
	if synth == nil {
		return "none"
	}
	if identified, ok := synth.(identifiedSynthesizer); ok {
		if identity := strings.TrimSpace(identified.CacheIdentity()); identity != "" {
			return identity
		}
	}
	return fmt.Sprintf("%T", synth)
}

func (s *Service) cachePath(key string) string {
	return filepath.Join(s.dir, key+".mp3")
}

func (s *Service) readCache(key string) ([]byte, bool, error) {
	data, err := os.ReadFile(s.cachePath(key))
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("tts: read cache: %w", err)
	}
	if len(data) == 0 || !looksLikeMP3(data) {
		_ = os.Remove(s.cachePath(key))
		return nil, false, nil
	}
	return data, true, nil
}

func (s *Service) writeCache(key string, data []byte) error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("tts: create cache directory: %w", err)
	}
	f, err := os.CreateTemp(s.dir, ".tts-*.mp3")
	if err != nil {
		return fmt.Errorf("tts: create cache file: %w", err)
	}
	name := f.Name()
	defer os.Remove(name)
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return fmt.Errorf("tts: secure cache file: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return fmt.Errorf("tts: write cache: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("tts: close cache: %w", err)
	}
	if err := os.Rename(name, s.cachePath(key)); err != nil {
		return fmt.Errorf("tts: save cache: %w", err)
	}
	return nil
}

// looksLikeMP3 accepts an ID3 tag or an MPEG audio frame header. The media
// player does the full decode; this only keeps an HTML error page from being
// saved as a permanent cache entry.
func looksLikeMP3(data []byte) bool {
	if len(data) < 4 {
		return false
	}
	if string(data[:3]) == "ID3" {
		return true
	}
	return data[0] == 0xff && data[1]&0xe0 == 0xe0
}
