// Package media serves the card page and the files cards refer to, and plays
// their sound.
//
// The page lives in an untrusted web view: it cannot call any Go method. It
// pulls what to show from /state and asks for the few things it needs over the
// same origin, which the app checks before acting.
package media

import (
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"io"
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

	Speed          float64
	PreservesPitch bool
	Volume         float64
}

// NewPlayer returns a player for the media directory dir.
func NewPlayer(dir string) *Player {
	return &Player{dir: dir, sounds: map[string]*audio.Sound{}, Speed: 1, PreservesPitch: true, Volume: 0.9}
}

// Play decodes and plays a media file, replacing whatever was playing.
func (p *Player) Play(name string) error {
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, `/\:`) {
		return fmt.Errorf("media: bad name %q", name)
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	sound, ok := p.sounds[name]
	if !ok {
		data, err := os.ReadFile(filepath.Join(p.dir, name))
		if err != nil {
			return fmt.Errorf("media: %s: %w", name, err)
		}
		sound, err = audio.DecodeSound(data)
		if err != nil {
			return fmt.Errorf("media: decode %s: %w", name, err)
		}
		// Keep a handful of decoded sounds; a card repeats often.
		if len(p.order) >= 8 {
			delete(p.sounds, p.order[0])
			p.order = p.order[1:]
		}
		p.sounds[name] = sound
		p.order = append(p.order, name)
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
	player.Play()
	p.current = player
	return nil
}

// Stop stops whatever is playing.
func (p *Player) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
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
