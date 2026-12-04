package media

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openanki/internal/render"
)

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
	for _, want := range []string{"window.cadence", "data-theme", "--accent"} {
		if !strings.Contains(body, want) {
			t.Errorf("page is missing %q", want)
		}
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
	for _, path := range []string{"/play?f=a.wav", "/key?k=space", "/open?u=https://example.com"} {
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403", path, rec.Code)
		}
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
