package app

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"openanki/internal/ai"
	"openanki/internal/llm"
	"openanki/internal/render"
	"openanki/internal/store"
)

// TestPreview renders the screens to PNG files, which is how the layout is
// checked without opening a window.
func TestPreview(t *testing.T) {
	if os.Getenv("PREVIEW") == "" {
		t.Skip("set PREVIEW=1 to write screenshots")
	}
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, filepath.Join(dir, "preview.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	if err := db.Seed(ctx, filepath.Join(dir, "media")); err != nil {
		t.Fatalf("seed: %v", err)
	}

	a := New(ctx, db, dir)
	if err := a.refresh(ctx); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	a.deckPath = a.firstReadyDeck()
	a.loadSession()
	a.stats = a.computeStats()
	a.search()

	// A configured provider, so the AI screens look like they do in use.
	a.ai.cfg = ai.Config{
		Providers: []ai.Provider{{
			ID: "p-openai", Kind: llm.OpenAI, Label: "OpenAI",
			BaseURL:   "https://api.openai.com/v1",
			TextModel: "gpt-6.1-sol", VisionModel: "gpt-6.1-sol", KeyHint: "…9f2c",
		}, {
			ID: "p-deepseek", Kind: llm.OpenAI, Label: "DeepSeek",
			BaseURL:   "https://api.deepseek.com/v1",
			TextModel: "deepseek-v4.1-flash", KeyHint: "…71a0",
		}},
		Study: "通俗讲解，不跳步；侧重考试高频考点。",
	}
	a.ai.cfg.Normalize()
	a.ai.svc.SetConfig(a.ai.cfg)
	configured := a.ai.cfg

	screens := []struct {
		name string
		set  func()
	}{
		{"study-question", func() { a.route = RouteStudy; a.sess.Revealed = false }},
		{"study-answer", func() { a.route = RouteStudy; a.sess.Revealed = true }},
		{"study-ai", func() {
			a.route = RouteStudy
			a.sess.Revealed = true
			if card, ok := a.sess.current(); ok {
				a.ai.panel = aiPanel{
					CardID: card.ID,
					Kind:   "explain",
					Label:  "讲透这个知识点",
					Text:   "折射是光从一种介质进入另一种介质时传播方向改变的现象。",
				}
			}
		}},
		{"browse", func() {
			a.ai.panel = aiPanel{}
			a.route = RouteBrowse
			a.browse.Selected = 0
			a.selectNote(0)
		}},
		{"generate", func() {
			a.route = RouteGenerate
			a.ai.gen = genState{
				Source:      "斯涅尔定律：n₁sinθ₁ = n₂sinθ₂，其中 n 是介质的折射率，θ 是光线与法线的夹角。",
				DeckPath:    a.deckPath,
				Count:       5,
				Instruction: "只考定义",
			}
		}},
		{"generate-drafts", func() {
			a.route = RouteGenerate
			a.ai.gen = genState{
				Source:   "斯涅尔定律：n₁sinθ₁ = n₂sinθ₂。",
				DeckPath: a.deckPath,
				Count:    5,
				Drafts: []ai.Draft{
					{Type: "basic", Front: "斯涅尔定律描述的是什么关系？", Back: "入射角与折射角的正弦之比等于两种介质折射率之比的倒数。"},
					{Type: "cloze", Text: "公式写作 $n_1\\sin\\theta_1 = {{c1::n_2\\sin\\theta_2}}$。"},
					{Type: "basic", Front: "折射率 n 的物理含义是什么？", Back: "光在真空中的速度与在该介质中速度之比。"},
				},
				Keep: []bool{true, true, true},
			}
		}},
		{"study-ai-off", func() {
			a.ai.cfg = ai.Config{}
			a.ai.svc.SetConfig(a.ai.cfg)
			a.route = RouteStudy
			a.sess.Revealed = true
		}},
		{"stats", func() {
			a.ai.cfg = configured
			a.ai.svc.SetConfig(a.ai.cfg)
			a.route = RouteStats
		}},
		{"settings", func() { a.route = RouteSettings }},
		{"settings-ai", func() {
			a.route = RouteSettings
			a.deckPath = "物理"
		}},
		{"provider-dialog", func() {
			a.route = RouteSettings
			a.openProviderDialog("Anthropic", -1)
		}},
		{"editor", func() {
			a.ai.dlg.Open = false
			a.route = RouteBrowse
			a.openEditorNew(a.deckPath)
		}},
		{"dark-study", func() {
			a.edit.Open = false
			a.dark = true
			a.themeKey = ""
			a.route = RouteStudy
			a.sess.Revealed = true
			a.ai.panel = aiPanel{
				CardID: "x", Kind: "explain", Label: "讲透这个知识点",
				Text: "在暗色下，讲解与卡片是同一张纸。",
			}
		}},
		{"dark-stats", func() { a.route = RouteStats }},
	}
	out := filepath.Join("testdata")
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, s := range screens {
		s.set()
		img := ui.Render(a.view, 1240, 830, 1)
		f, err := os.Create(filepath.Join(out, s.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
}

func TestNotePreviewHTML(t *testing.T) {
	a := &App{rnd: render.New()}
	html := a.rnd.Card(render.Note{
		Model: render.Cloze,
		Text:  "地球是第 {{c1::三}} 颗行星。",
	}, render.Question)
	if html == "" {
		t.Fatal("empty card")
	}
	_ = time.Now
}
