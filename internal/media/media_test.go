package media

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openanki/internal/render"
)

type fakeSpeech struct {
	data  []byte
	key   string
	err   error
	calls int
	text  string
}

func (f *fakeSpeech) Audio(_ context.Context, text string) ([]byte, string, error) {
	f.calls++
	f.text = text
	return f.data, f.key, f.err
}

func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	srv := NewServer(dir)
	srv.HighlightCSS = func() string { return ".chroma{}" }
	return srv, dir
}

func TestServesTheCardPage(t *testing.T) {
	srv, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"window.cadence", "data-theme", "--accent", `id="speak-pill"`, `fetch("speak"`,
		"speakNow", `"pointerdown"`,
		"@media (max-width: 520px)", "-webkit-mask", "min-height: 44px",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page is missing %q", want)
		}
	}
	if strings.Contains(body, "\U0001F50A") {
		t.Error("page uses an emoji as its audio icon")
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("content type %q", ct)
	}
}

func TestStateAndHighlight(t *testing.T) {
	srv, _ := newTestServer(t)
	srv.SetPayload(&Payload{HTML: "<p>hi</p>", Theme: "dark"}, false)

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/state", nil))
	var got Payload
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("state is not JSON: %v", err)
	}
	if got.HTML != "<p>hi</p>" || got.Theme != "dark" || got.Seq == 0 {
		t.Errorf("payload = %+v", got)
	}

	// A quiet update keeps the sequence, so the page does not re-animate.
	srv.SetPayload(&Payload{HTML: "<p>ho</p>", Theme: "light"}, true)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/state", nil))
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Seq != 1 {
		t.Errorf("quiet update changed the sequence to %d", got.Seq)
	}

	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/highlight.css", nil))
	if !strings.Contains(rec.Body.String(), ".chroma") {
		t.Errorf("highlight stylesheet is empty")
	}
}

func TestMediaFilesAndTraversal(t *testing.T) {
	srv, dir := newTestServer(t)
	svg := `<svg xmlns="http://www.w3.org/2000/svg"></svg>`
	if err := os.WriteFile(filepath.Join(dir, "curve.svg"), []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/media/curve.svg", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/svg+xml" {
		t.Errorf("content type %q", ct)
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Error("an SVG should be served with a restrictive policy")
	}

	for _, path := range []string{"/media/../secret.txt", "/media/%2e%2e/x", "/media/"} {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code == http.StatusOK {
			t.Errorf("%s was served", path)
		}
	}
}

func TestGuardedEndpoints(t *testing.T) {
	srv, dir := newTestServer(t)
	srv.Guard = func(r *http.Request) bool { return false }

	if err := os.WriteFile(filepath.Join(dir, "a.wav"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/play?f=a.wav", "/key?k=space", "/open?u=https://example.com", "/speak"} {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403", path, rec.Code)
		}
	}
}

func TestSpeakValidatesAndPlays(t *testing.T) {
	srv, _ := newTestServer(t)
	speech := &fakeSpeech{data: []byte("mp3"), key: "cache-key"}
	srv.TTS = speech
	var playedKey string
	srv.PlaySpeech = func(key string, data []byte) error {
		playedKey = key
		if string(data) != "mp3" {
			t.Fatalf("played data = %q", data)
		}
		return nil
	}

	for _, body := range []string{"", " \n\t "} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/speak", strings.NewReader(body))
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("empty body: status %d", rec.Code)
		}
	}
	if speech.calls != 0 {
		t.Fatalf("invalid text reached the synthesizer %d times", speech.calls)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/speak", strings.NewReader(" こんにちは "))
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if speech.text != "こんにちは" {
		t.Errorf("synthesized text = %q", speech.text)
	}
	if playedKey != "cache-key" {
		t.Errorf("played key = %q", playedKey)
	}
}

func TestSpeakFailureIsJSONAndDoesNotPlay(t *testing.T) {
	srv, _ := newTestServer(t)
	srv.TTS = &fakeSpeech{err: errors.New("offline")}
	played := false
	srv.PlaySpeech = func(string, []byte) error {
		played = true
		return nil
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/speak", strings.NewReader("かな")))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("error is not JSON: %v", err)
	}
	if body["error"] == "" {
		t.Error("error message is empty")
	}
	if played {
		t.Error("failed synthesis still reached the player")
	}
}

func TestSpeakRequiresMethodAndConfiguration(t *testing.T) {
	srv, _ := newTestServer(t)
	srv.TTS = &fakeSpeech{data: []byte("mp3"), key: "k"}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/speak", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET status = %d", rec.Code)
	}

	srv.TTS = nil
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/speak", strings.NewReader("かな")))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("unconfigured status = %d", rec.Code)
	}

	srv.TTS = &fakeSpeech{data: []byte("mp3"), key: "k"}
	srv.SpeechEnabled = func() bool { return false }
	if srv.SpeechAvailable() {
		t.Error("SpeechAvailable ignored the preference seam")
	}
}

func TestPlayerRejectsBadNames(t *testing.T) {
	p := NewPlayer(t.TempDir())
	for _, name := range []string{"", "../x.wav", "a/b.wav", `..\\x.wav`} {
		if err := p.Play(name); err == nil {
			t.Errorf("played %q", name)
		}
	}
}

func TestPlayerRejectsEmptyOrInvalidSpeechBytes(t *testing.T) {
	p := NewPlayer(t.TempDir())
	if err := p.PlayData("", mp3Bytes()); err == nil {
		t.Error("empty key was accepted")
	}
	if err := p.PlayData("k", nil); err == nil {
		t.Error("empty audio was accepted")
	}
	if err := p.PlayData("k", []byte("not mp3")); err == nil {
		t.Error("invalid audio was accepted")
	}
}

func mp3Bytes() []byte { return []byte{0xff, 0xfb, 0x90, 0x64, 0, 0, 0, 0} }

func TestPlayAllSkipsNamesItCannotPlay(t *testing.T) {
	p := NewPlayer(t.TempDir())
	// A card with one bad reference still plays the rest, and a list of only
	// bad names is not an error: there is simply nothing to play.
	if err := p.PlayAll([]string{"", "../x.wav", "a/b.wav"}); err != nil {
		t.Errorf("unplayable names should be skipped, not fatal: %v", err)
	}
	if err := p.PlayAll(nil); err != nil {
		t.Errorf("an empty list should be a no-op: %v", err)
	}
}

func TestPayloadCarriesRenderedHTML(t *testing.T) {
	r := render.New()
	html := r.Card(render.Note{Model: render.Basic, Front: "**x**"}, render.Question)
	srv, _ := newTestServer(t)
	srv.SetPayload(&Payload{HTML: html, Theme: "light", Colors: map[string]string{"accent": "#5b5bd6"}}, false)
	state := srv.PayloadJSON()
	if !strings.Contains(state, "accent") || !strings.Contains(state, "strong") {
		t.Errorf("payload JSON = %s", state)
	}
}
