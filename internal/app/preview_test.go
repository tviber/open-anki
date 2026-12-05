package app

import (
	"context"
	"fmt"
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

	type previewScreen struct {
		name string
		set  func()
	}
	screens := []previewScreen{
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
			a.browse.Detail = false
			a.confirmDelete = ""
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
		{"quest", func() {
			a.route = RouteQuest
			if a.game != nil {
				a.game.Profile.XP = 2700
				a.game.Profile.Coins = 240
				a.game.Profile.Combo = 7
				a.game.Profile.BestCombo = 12
				a.game.Profile.TotalAnswered = 128
				a.game.Profile.TotalCorrect = 112
				a.game.Profile.DailyReviewed = 18
				a.game.Profile.DailyCorrect = 15
				a.game.Profile.DailyMaxCombo = 7
				a.game.Profile.DailyMaxWatering = 5
				a.game.Profile.BestWatering = 8
				a.game.Profile.StreakDays = 9
				a.game.Profile.BestStreak = 9
				a.game.Profile.Shields = 2
				a.game.Profile.Achievements = map[string]bool{
					"first_steps": true,
					"combo_10":    true,
					"streak_7":    true,
					"century":     true,
				}
				a.game.Profile.ClaimedQuests = map[string]bool{"daily_review": true}
			}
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
		{"deck-dialog", func() {
			a.route = RouteBrowse
			a.openDeckDialog("", a.deckPath)
		}},
		{"deck-delete", func() {
			a.route = RouteBrowse
			if len(a.decks) > 0 {
				a.confirmDeleteDeck = a.decks[0].ID
			}
		}},
		{"editor", func() {
			a.ai.dlg.Open = false
			a.route = RouteBrowse
			a.openEditorNew(a.deckPath)
		}},
		{"dark-study", func() {
			a.edit.Open = false
			a.route = RouteStudy
			a.sess.Revealed = true
			a.ai.panel = aiPanel{
				CardID: "x", Kind: "explain", Label: "讲透这个知识点",
				Text: "在暗色下，讲解与卡片是同一张纸。",
			}
		}},
		{"dark-stats", func() { a.route = RouteStats }},
		{"dark-quest", func() { a.route = RouteQuest }},
	}
	out := filepath.Join("testdata")
	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	// A screen's theme is set here, not in its setup, so no screenshot can
	// inherit the appearance of the one before it.
	darkScreens := map[string]bool{
		"dark-study": true,
		"dark-stats": true,
		"dark-quest": true,
	}
	render := func(name string, width, height int) {
		img := ui.Render(a.view, width, height, 1)
		f, err := os.Create(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	reset := func() {
		a.ai.panel = aiPanel{}
		a.ai.dlg = aiDialog{}
		a.ai.sheet.Open = false
		a.ai.edit.Open = false
		a.edit.Open = false
		a.deckDialog.Open = false
		a.deckOpen = false
		a.confirmDelete = ""
		a.confirmDeleteDeck = ""
		a.message = ""
	}
	for _, s := range screens {
		a.dark = darkScreens[s.name]
		a.themeKey = ""
		reset()
		s.set()
		render(s.name+".png", 1240, 830)
	}

	// The note detail is a phone-only screen: the desktop browser keeps its
	// list and preview side by side.
	screens = append(screens,
		previewScreen{"browse-detail", func() {
			a.ai.panel = aiPanel{}
			a.route = RouteBrowse
			a.browse.Detail = true
			a.confirmDelete = ""
			a.browse.Selected = 0
			a.selectNote(0)
		}},
		previewScreen{"browse-detail-delete", func() {
			a.ai.panel = aiPanel{}
			a.route = RouteBrowse
			a.browse.Detail = true
			a.browse.Selected = 0
			a.selectNote(0)
			if len(a.browse.Results) > 0 {
				a.confirmDelete = a.browse.Results[0].ID
			}
		}},
	)

	// Phone screens are rendered at the same logical width as an iPhone 13/14
	// and at the smallest width the app supports. The second pass catches
	// layouts that only work because a desktop-sized card or panel hides the
	// overflow.
	for _, width := range []int{390, 320} {
		for _, s := range screens {
			a.dark = darkScreens[s.name]
			a.themeKey = ""
			reset()
			s.set()
			render(fmt.Sprintf("mobile-%d-%s.png", width, s.name), width, 844)
		}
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

func TestMobileTouchTargets(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, filepath.Join(dir, "touch.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Seed(ctx, filepath.Join(dir, "media")); err != nil {
		t.Fatal(err)
	}
	a := New(ctx, db, dir)
	if err := a.refresh(ctx); err != nil {
		t.Fatal(err)
	}
	a.deckPath = a.firstReadyDeck()
	a.loadSession()

	check := func(width int, labels ...string) {
		t.Helper()
		tt := ui.NewTester(a.view, width, 844)
		for _, label := range labels {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("%d: no visible target %q", width, label)
			}
			if r.W < mobileTouch || r.H < mobileTouch {
				t.Fatalf("%d: %q is %.1fx%.1f, want at least %.0f", width, label, r.W, r.H, mobileTouch)
			}
			if r.X < 0 || r.X+r.W > float32(width) {
				t.Fatalf("%d: %q spans %.1f..%.1f, outside the screen", width, label, r.X, r.X+r.W)
			}
		}
	}

	a.route = RouteStudy
	for _, width := range []int{390, 320} {
		check(width, "\u7f16\u8f91\u5361\u7247", "\u66f4\u591a\u64cd\u4f5c")
	}

	a.route = RouteBrowse
	a.search()
	a.browse.Detail = true
	a.browse.Selected = 0
	a.selectNote(0)
	for _, width := range []int{390, 320} {
		check(width, "\u8fd4\u56de\u5217\u8868", "\u7f16\u8f91\u5361\u7247", "\u66f4\u591a\u64cd\u4f5c")
	}

	a.ai.cfg = ai.Config{Providers: []ai.Provider{{
		ID: "touch", Kind: llm.OpenAI, Label: "Touch",
		BaseURL: "https://example.com/v1", TextModel: "touch-model",
	}}}
	a.ai.cfg.Normalize()
	a.ai.svc.SetConfig(a.ai.cfg)
	a.route = RouteStudy
	a.sess.Revealed = true
	tt := ui.NewTester(a.view, 390, 844)
	tt.SetInsets(47, 0, 34, 0)
	for _, label := range []string{"\u5b66\u4e60", "\u6d4f\u89c8", "\u751f\u6210", "\u7edf\u8ba1", "\u8bbe\u7f6e"} {
		info, ok := tt.AccessByRole(ui.RoleTab, label)
		if !ok {
			t.Fatalf("no tab %q with a home indicator inset", label)
		}
		if info.Bounds.H < mobileTouch {
			t.Fatalf("tab %q is %.1f high above the home indicator, want at least %.0f",
				label, info.Bounds.H, mobileTouch)
		}
		if info.Bounds.Y < 0 || info.Bounds.Y+info.Bounds.H > 844-34 {
			t.Fatalf("tab %q at %.1f..%.1f crosses the safe area",
				label, info.Bounds.Y, info.Bounds.Y+info.Bounds.H)
		}
	}
	info, ok := tt.AccessByRole(ui.RoleButton, "\u6362\u4e2a\u89d2\u5ea6\u8003\u6211")
	if !ok {
		t.Fatal("the lone AI action is not exposed as a button")
	}
	if want := float32(390 - 2*mobileGutter); info.Bounds.W < want {
		t.Fatalf("the lone AI action is %.1f wide, want %.0f", info.Bounds.W, want)
	}

	screens := []struct {
		name  string
		route Route
		set   func()
	}{
		{"study", RouteStudy, func() { a.sess.Revealed = true }},
		{"browse", RouteBrowse, func() { a.browse.Detail = false }},
		{"browse-detail", RouteBrowse, func() {
			a.browse.Detail = true
			a.browse.Selected = 0
			a.selectNote(0)
		}},
		{"browse-delete", RouteBrowse, func() {
			a.browse.Detail = true
			a.browse.Selected = 0
			a.selectNote(0)
			if len(a.browse.Results) > 0 {
				a.confirmDelete = a.browse.Results[0].ID
			}
		}},
		{"generate", RouteGenerate, func() {}},
		{"stats", RouteStats, func() {}},
		{"settings", RouteSettings, func() {}},
		{"quest", RouteQuest, func() {}},
	}
	for _, screen := range screens {
		a.ai.panel = aiPanel{}
		a.route = screen.route
		screen.set()
		tt := ui.NewTester(a.view, 320, 844)
		for _, control := range tt.AccessAll() {
			if control.Offscreen || control.Role != ui.RoleButton {
				continue
			}
			if control.Bounds.W < mobileTouch || control.Bounds.H < mobileTouch {
				t.Errorf("%s: %q is %.1fx%.1f, want at least %.0f",
					screen.name, control.Name, control.Bounds.W, control.Bounds.H, mobileTouch)
			}
			if control.Bounds.X < 0 || control.Bounds.X+control.Bounds.W > 320 {
				t.Errorf("%s: %q spans %.1f..%.1f, outside the screen",
					screen.name, control.Name, control.Bounds.X, control.Bounds.X+control.Bounds.W)
			}
		}
	}

	a.route = RouteBrowse
	a.browse.Detail = true
	a.browse.Selected = 0
	a.selectNote(0)
	tt = ui.NewTester(a.view, 320, 844)
	for _, label := range []string{"\u95ee\u9898", "\u7b54\u6848"} {
		control, ok := tt.AccessByRole(ui.RoleRadio, label)
		if !ok || control.Bounds.H < mobileTouch {
			t.Errorf("browse segment %q is %.1f high, want at least %.0f",
				label, control.Bounds.H, mobileTouch)
		}
	}

	a.route = RouteSettings
	tt = ui.NewTester(a.view, 320, 844)
	for _, label := range []string{"跟随系统", "浅色", "深色"} {
		control, ok := tt.AccessByRole(ui.RoleRadio, label)
		if !ok || control.Bounds.H < mobileTouch {
			t.Errorf("theme segment %q is %.1f high, want at least %.0f",
				label, control.Bounds.H, mobileTouch)
		}
	}
	for _, label := range []string{
		"变速时保持音高", "卡片出现时自动播放", "Quest 音效", "循环播放",
		"假名发音", "显示快捷键提示",
	} {
		if _, ok := tt.AccessByRole(ui.RoleSwitch, label); !ok {
			t.Errorf("settings switch %q has no accessible name", label)
		}
	}
}

func TestMobileTabNavigation(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, filepath.Join(dir, "tabs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Seed(ctx, filepath.Join(dir, "media")); err != nil {
		t.Fatal(err)
	}
	a := New(ctx, db, dir)
	if err := a.refresh(ctx); err != nil {
		t.Fatal(err)
	}
	a.deckPath = a.firstReadyDeck()
	a.loadSession()

	tt := ui.NewTester(a.view, 390, 844)
	if err := tt.Click("\u6d4f\u89c8"); err != nil {
		t.Fatal(err)
	}
	if a.route != RouteBrowse {
		t.Fatalf("browse tab opened %v", a.route)
	}

	a.browse.Detail = true
	a.browse.Selected = 0
	a.selectNote(0)
	tt = ui.NewTester(a.view, 390, 844)
	if err := tt.Click("\u6d4f\u89c8"); err != nil {
		t.Fatal(err)
	}
	if a.browse.Detail {
		t.Fatal("browse tab did not return to the list")
	}

	a.route = RouteQuest
	tt = ui.NewTester(a.view, 390, 844)
	if err := tt.Click("\u5b66\u4e60"); err != nil {
		t.Fatal(err)
	}
	if a.route != RouteStudy {
		t.Fatalf("study tab left the quest on %v", a.route)
	}

	tt = ui.NewTester(a.view, 390, 844)
	if err := tt.Click("\u5207\u6362\u724c\u7ec4"); err != nil {
		t.Fatal(err)
	}
	if !a.deckOpen {
		t.Fatal("the deck switcher did not open its sheet")
	}
}
