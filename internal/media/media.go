// Package media serves the card page and the files cards refer to, and plays
// their sound.
//
// The page lives in an untrusted web view: it cannot call any Go method. It
// pulls what to show from /state and asks for the few things it needs over the
// same origin, which the app checks before acting.
package media

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"embed"

	"github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/mp3"
	_ "github.com/egoist/mygo/audio/vorbis"

	"openanki/internal/tts"
)

//go:embed web
var web embed.FS

// Payload is what the card page shows, as JSON: the rendered HTML plus the
// colors that make the web view blend into the native window around it.
type Payload struct {
	HTML   string            `json:"html"`
	Seq    int64             `json:"seq"`
	Theme  string            `json:"theme"`
	Colors map[string]string `json:"colors"`
	Empty  bool              `json:"empty"`
	Speech bool              `json:"speech"`
}

// SpeechSynthesizer returns cached MP3 audio for a short text. It is an
// interface so media tests and future providers need no network.
type SpeechSynthesizer interface {
	Audio(ctx context.Context, text string) ([]byte, string, error)
}

// Server answers the card scheme.
type Server struct {
	// Dir is where media files live.
	Dir string
	// HighlightCSS returns the stylesheet for code blocks.
	HighlightCSS func() string
	// Guard reports whether a request comes from the card page the app made.
	// Requests that fail it are refused, so that nothing else on the machine
	// can drive the session.
	Guard func(r *http.Request) bool
	// OnKey receives review keys typed into the page while it holds the
	// keyboard.
	OnKey func(key string)
	// OnOpen receives links the card wants to open in the browser.
	OnOpen func(url string)
	// Player plays the audio of a card.
	Player *Player
	// TTS produces cached speech audio. Nil disables /speak; it is set after
	// construction so the app still boots if speech is not available.
	TTS SpeechSynthesizer
	// SpeechEnabled is the seam for a future "kana audio" preference. Nil
	// means the feature is enabled whenever TTS is configured.
	SpeechEnabled func() bool
	// PlaySpeech plays synthesized audio; tests inject this, production uses
	// Player.PlayData. The page never supplies a path or URL.
	PlaySpeech func(key string, data []byte) error

	state atomic.Pointer[Payload]
	seq   atomic.Int64

	pageHash string
}

// NewServer returns a server for the media directory dir.
func NewServer(dir string) *Server {
	page, _ := web.ReadFile("web/card.html")
	sum := sha1.Sum(page)
	return &Server{Dir: dir, Player: NewPlayer(dir), pageHash: fmt.Sprintf("%x", sum[:8])}
}

// PageHTML is the card page itself.
func PageHTML() ([]byte, error) { return web.ReadFile("web/card.html") }

// SetPayload replaces what the page shows. A quiet update keeps the sequence
// number, so the page does not replay its entrance animation for a change of
// colors alone.
func (s *Server) SetPayload(p *Payload, quiet bool) *Payload {
	if quiet {
		p.Seq = s.seq.Load()
	} else {
		p.Seq = s.seq.Add(1)
	}
	s.state.Store(p)
	return p
}

// SpeechAvailable reports whether the page should offer pronunciation and
// whether /speak can currently answer.
func (s *Server) SpeechAvailable() bool {
	if s.TTS == nil {
		return false
	}
	return s.SpeechEnabled == nil || s.SpeechEnabled()
}

// PayloadJSON returns the current payload, ready to hand to the page.
func (s *Server) PayloadJSON() string {
	p := s.state.Load()
	if p == nil {
		return `{"empty":true}`
	}
	b, err := json.Marshal(p)
	if err != nil {
		return `{"empty":true}`
	}
	return string(b)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	p := path.Clean("/" + r.URL.Path)

	switch {
	case p == "/" || p == "/index.html":
		page, err := PageHTML()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)

	case p == "/highlight.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if s.HighlightCSS != nil {
			io.WriteString(w, s.HighlightCSS())
		}

	case p == "/state":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, s.PayloadJSON())

	case strings.HasPrefix(p, "/media/"):
		s.serveFile(w, r, strings.TrimPrefix(p, "/media/"))

	case p == "/play":
		if !s.allowed(w, r) {
			return
		}
		name := r.URL.Query().Get("f")
		if err := s.Player.Play(name); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	case p == "/speak":
		if !s.allowed(w, r) {
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeSpeechError(w, http.StatusMethodNotAllowed, "请使用 POST 请求朗读")
			return
		}
		if !s.SpeechAvailable() {
			writeSpeechError(w, http.StatusServiceUnavailable, "语音合成暂不可用")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeSpeechError(w, http.StatusRequestEntityTooLarge, "朗读文本过长")
				return
			}
			writeSpeechError(w, http.StatusBadRequest, "无法读取朗读文本")
			return
		}
		text, err := tts.Normalize(string(body))
		if err != nil {
			switch {
			case errors.Is(err, tts.ErrEmptyText):
				writeSpeechError(w, http.StatusBadRequest, "没有可朗读的文本")
			case errors.Is(err, tts.ErrTextLong):
				writeSpeechError(w, http.StatusBadRequest, "朗读文本过长")
			default:
				writeSpeechError(w, http.StatusBadRequest, "朗读文本包含不支持的字符")
			}
			return
		}
		data, key, err := s.TTS.Audio(r.Context(), text)
		if err != nil {
			log.Printf("media: speak: %v", err)
			writeSpeechError(w, http.StatusBadGateway, "语音服务暂不可用，请检查网络后重试")
			return
		}
		play := s.PlaySpeech
		if play == nil && s.Player != nil {
			play = s.Player.PlayData
		}
		if play == nil {
			writeSpeechError(w, http.StatusServiceUnavailable, "音频播放器暂不可用")
			return
		}
		if err := play(key, data); err != nil {
			log.Printf("media: play speech: %v", err)
			writeSpeechError(w, http.StatusInternalServerError, "生成的音频无法播放")
			return
		}
		w.WriteHeader(http.StatusNoContent)

	case p == "/key":
		if !s.allowed(w, r) {
			return
		}
		if s.OnKey != nil {
			s.OnKey(r.URL.Query().Get("k"))
		}
		w.WriteHeader(http.StatusNoContent)

	case p == "/open":
		if !s.allowed(w, r) {
			return
		}
		if s.OnOpen != nil {
			s.OnOpen(r.URL.Query().Get("u"))
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		http.NotFound(w, r)
	}
}

func writeSpeechError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (s *Server) allowed(w http.ResponseWriter, r *http.Request) bool {
	if s.Guard == nil || s.Guard(r) {
		return true
	}
	http.Error(w, "forbidden", http.StatusForbidden)
	return false
}

// serveFile reads one file of the media directory, with range support so that
// an <img> or a <video> can stream it.
func (s *Server) serveFile(w http.ResponseWriter, r *http.Request, name string) {
	name = strings.TrimPrefix(name, "/")
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, `\:`) {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(s.Dir, filepath.FromSlash(name))
	if !strings.HasPrefix(full, filepath.Clean(s.Dir)+string(os.PathSeparator)) {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	if ct := contentType(name); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	if strings.HasSuffix(strings.ToLower(name), ".svg") {
		// An SVG is a document, not just an image: keep it from running
		// anything even if a note brings one of its own.
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	}
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, name, info.ModTime(), f)
}

func contentType(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".svg":
		return "image/svg+xml"
	case ".webp":
		return "image/webp"
	case ".woff2":
		return "font/woff2"
	}
	if ct := mime.TypeByExtension(filepath.Ext(name)); ct != "" {
		return ct
	}
	return "application/octet-stream"
}

// ---------------------------------------------------------------------------
// Audio

// Player plays a card's sound from Go rather than from the page: WebKitGTK
// cannot stream media from a custom scheme, and playing in Go means speed,
// pitch and volume are the app's, on every platform.
type Player struct {
	mu      sync.Mutex
	dir     string
	sounds  map[string]*audio.Sound
	order   []string
	current *audio.Player
	// single reports whether current plays a list of one, the only case where
	// the player itself can loop.
	single bool
	// gen counts the play requests, so that a callback from a sound that has
	// since been replaced knows it is stale.
	gen int

	Speed          float64
	PreservesPitch bool
	Volume         float64
	Loop           bool
}

// NewPlayer returns a player for the media directory dir.
func NewPlayer(dir string) *Player {
	return &Player{dir: dir, sounds: map[string]*audio.Sound{}, Speed: 1, PreservesPitch: true, Volume: 0.9}
}

// Play decodes and plays a media file, replacing whatever was playing. A name
// that cannot be a media file is refused rather than skipped.
func (p *Player) Play(name string) error {
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, `/\:`) {
		return fmt.Errorf("media: bad name %q", name)
	}
	return p.PlayAll([]string{name})
}

// PlayAll plays files one after another, each starting when the one before it
// ends. With Loop on the whole list repeats, which is what a warm-up exercise
// and a phrase to shadow both want. A name that cannot be played is skipped,
// so that one bad reference in a card does not silence the rest.
func (p *Player) PlayAll(names []string) error {
	names = cleanNames(names)
	if len(names) == 0 {
		return nil
	}
	p.mu.Lock()
	p.gen++
	gen := p.gen
	p.mu.Unlock()
	return p.playFrom(names, 0, gen)
}

// PlayData plays audio decoded from bytes and caches it by key. It is for
// generated speech, which lives in the TTS cache rather than the media folder.
// It intentionally does not loop with the card's Loop setting: a pronunciation
// is a one-shot action.
func (p *Player) PlayData(key string, data []byte) error {
	if key == "" || len(data) == 0 {
		return errors.New("media: empty audio data")
	}
	p.mu.Lock()
	p.gen++
	gen := p.gen
	p.mu.Unlock()

	p.mu.Lock()
	if p.gen != gen {
		p.mu.Unlock()
		return nil
	}
	sound, err := p.soundData("speech:"+key, data)
	if err != nil {
		p.mu.Unlock()
		return err
	}
	if p.current != nil {
		p.current.Stop()
		p.current.Close()
		p.current = nil
	}
	player := sound.NewPlayer().
		SetVolume(p.Volume).
		SetSpeed(p.Speed).
		SetPreservesPitch(p.PreservesPitch)
	p.single = false // a generated pronunciation is never part of the loop
	p.current = player
	p.mu.Unlock()
	player.Play()
	return nil
}

func (p *Player) playFrom(names []string, i, gen int) error {
	p.mu.Lock()
	if p.gen != gen {
		p.mu.Unlock()
		return nil // a newer request took over
	}
	sound, err := p.sound(names[i])
	if err != nil {
		p.mu.Unlock()
		return err
	}
	if p.current != nil {
		p.current.Stop()
		p.current.Close()
		p.current = nil
	}
	last := i == len(names)-1
	player := sound.NewPlayer().
		SetVolume(p.Volume).
		SetSpeed(p.Speed).
		SetPreservesPitch(p.PreservesPitch)
	p.single = len(names) == 1
	switch {
	case p.Loop && p.single:
		// One file loops by itself, without the gap a restart would leave.
		player.SetLoop(true)
	case p.Loop || !last:
		next := i + 1
		if next >= len(names) {
			next = 0
		}
		player.OnEnd(func() { _ = p.playFrom(names, next, gen) })
	}
	p.current = player
	p.mu.Unlock()
	player.Play()
	return nil
}

// sound returns a decoded file, decoding it the first time it is asked for.
// The caller holds the lock.
func (p *Player) sound(name string) (*audio.Sound, error) {
	if s, ok := p.sounds[name]; ok {
		return s, nil
	}
	data, err := os.ReadFile(filepath.Join(p.dir, name))
	if err != nil {
		return nil, fmt.Errorf("media: %s: %w", name, err)
	}
	return p.soundData(name, data)
}

// soundData decodes bytes under the caller's lock and keeps a short LRU.
func (p *Player) soundData(name string, data []byte) (*audio.Sound, error) {
	if s, ok := p.sounds[name]; ok {
		return s, nil
	}
	sound, err := audio.DecodeSound(data)
	if err != nil {
		return nil, fmt.Errorf("media: decode %s: %w", name, err)
	}
	// Keep a handful of decoded sounds; a card repeats often.
	if len(p.order) >= 8 {
		delete(p.sounds, p.order[0])
		p.order = p.order[1:]
	}
	p.sounds[name] = sound
	p.order = append(p.order, name)
	return sound, nil
}

// cleanNames drops what cannot be played, so that one bad name in a card does
// not stop the sounds after it.
func cleanNames(names []string) []string {
	out := make([]string, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, `/\:`) {
			continue
		}
		out = append(out, name)
	}
	return out
}

// Stop stops whatever is playing, and whatever was queued after it.
func (p *Player) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.gen++
	if p.current != nil {
		p.current.Stop()
		p.current.Close()
		p.current = nil
	}
}

// SetSpeed changes the playback rate of the next sound, and of the one playing.
func (p *Player) SetSpeed(speed float64) {
	if speed <= 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Speed = speed
	if p.current != nil {
		p.current.SetSpeed(speed)
	}
}

// SetPreservesPitch decides whether speed changes the pitch.
func (p *Player) SetPreservesPitch(on bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.PreservesPitch = on
	if p.current != nil {
		p.current.SetPreservesPitch(on)
	}
}

// SetLoop decides whether a card's sounds repeat.
func (p *Player) SetLoop(on bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Loop = on
	if p.current != nil && p.single {
		p.current.SetLoop(on)
	}
}
