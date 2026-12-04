// Package app is the application: the window, the screens, and the loop that
// keeps the native interface and the card web view in step.
package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"openanki/internal/game"
	"openanki/internal/media"
	"openanki/internal/render"
	"openanki/internal/sched"
	"openanki/internal/store"
	"openanki/internal/tts"
)

// Route is the screen shown beside the sidebar.
type Route int

const (
	RouteStudy Route = iota
	RouteQuest
	RouteBrowse
	RouteGenerate
	RouteStats
	RouteSettings
)

// Prefs are the settings the user can change.
type Prefs struct {
	Retention     float64 `json:"retention"`
	NewPerDay     int     `json:"newPerDay"`
	DailyGoal     int     `json:"dailyGoal"`
	ThemeMode     string  `json:"theme"`
	AudioSpeed    float64 `json:"audioSpeed"`
	PreservePitch bool    `json:"preservePitch"`
	// AutoPlay plays a card's sound as soon as the card is on screen, which
	// is how a language deck is meant to be used.
	AutoPlay bool `json:"autoPlay"`
	// LoopAudio repeats a card's sound until the next card, for a phrase to
	// shadow or an exercise to sing along with.
	LoopAudio   bool `json:"loopAudio"`
	KanaSpeech  bool `json:"kanaSpeech"`
	GameSounds  bool `json:"gameSounds"`
	BrowserSide int  `json:"browserSide"` // 0 question, 1 answer
	ShowHints   bool `json:"showHints"`
}

func defaultPrefs() Prefs {
	return Prefs{
		Retention:     0.9,
		NewPerDay:     20,
		DailyGoal:     60,
		ThemeMode:     "system",
		AudioSpeed:    1,
		PreservePitch: true,
		AutoPlay:      true,
		KanaSpeech:    true,
		GameSounds:    true,
		BrowserSide:   1,
		ShowHints:     true,
	}
}

// App holds everything the window draws.
type App struct {
	Win *mygo.Window
	db  *store.DB
	srv *media.Server
	sfx *media.Player
	rnd *render.Renderer

	cfg  sched.Config
	pref Prefs

	// ai is the model layer: settings, keys, and the panel under a card.
	// It is nil only in a window built before its data exists.
	ai   *aiState
	game *game.Engine

	route    Route
	deckPath string
	decks    []*store.Deck
	counts   map[string]store.Counts
	tags     map[string]int
	// compact is true while the window is narrow enough for the phone
	// layout: no sidebar, a bottom bar, and screens that use the full width.
	compact  bool
	deckOpen bool

	sess   Session
	browse Browse
	stats  Stats
	edit   Editor

	deckDialog        DeckDialog
	confirmDeleteDeck string

	cardView *mygo.WebView
	cardPage *mygo.Page
	svc      ui.Services

	busy    bool
	message string // a short line under the title, for results and errors
	// audioSig is the card and side whose sound has been played, so that a
	// redraw does not start the same sound twice.
	audioSig      string
	collapsedRaw  string // deck paths the user folded, joined by NUL
	menuDeck      string
	menuOpen      bool
	searchFocus   bool
	confirmDelete string

	theme       *ui.Theme
	themeKey    string
	pushedTheme string
	dark        bool
	themeReady  bool // the appearance can only be set once the app runs

	ctx context.Context
}

// New wires the app to its data and returns it.
func New(ctx context.Context, db *store.DB, dataDir string) *App {
	srv := media.NewServer(filepath.Join(dataDir, "media"))
	srv.TTS = tts.New(filepath.Join(dataDir, "tts"), tts.NewFallback(
		tts.NewEdge(),
		tts.NewBaidu(),
		tts.NewGoogle(),
	))
	rnd := render.New()
	srv.HighlightCSS = rnd.HighlightCSS

	a := &App{
		db:     db,
		srv:    srv,
		rnd:    rnd,
		cfg:    sched.DefaultConfig(),
		pref:   defaultPrefs(),
		counts: map[string]store.Counts{},
		tags:   map[string]int{},
		ctx:    ctx,
	}
	writeQuestSFX(filepath.Join(dataDir, "sfx"))
	a.sfx = media.NewPlayer(filepath.Join(dataDir, "sfx"))
	a.sfx.Volume = 0.55
	a.ai = newAIState(ctx, db, dataDir)
	a.game = game.Load(dataDir)
	a.loadPrefs()
	srv.SpeechEnabled = func() bool { return a.pref.KanaSpeech }
	srv.Player.SetSpeed(a.pref.AudioSpeed)
	srv.Player.SetPreservesPitch(a.pref.PreservePitch)
	srv.Player.SetLoop(a.pref.LoopAudio)
	srv.OnKey = func(key string) {
		if win := a.Win; win != nil {
			win.Update(func() { a.handleKey(key) })
		}
	}
	srv.OnOpen = func(url string) {
		if !ui.SafeToOpen(url) {
			return
		}
		mygo.RunOnMain(func() {
			a.svc.OpenURL(url)
		})
	}
	return a
}

// Server is the protocol handler the app registers before its window exists.
func (a *App) Server() *media.Server { return a.srv }

// Start opens the collection, fills the demo content on first run, and picks
// the screen to show.
func (a *App) Start() error {
	if err := a.db.Seed(a.ctx, a.srv.Dir); err != nil {
		return err
	}
	if err := a.db.SeedLibrary(a.ctx, a.srv.Dir); err != nil {
		return err
	}
	if err := a.refresh(a.ctx); err != nil {
		return err
	}
	if a.deckPath == "" {
		a.deckPath = a.firstReadyDeck()
	}
	a.loadSession()
	a.search()
	a.loadStats()
	return nil
}

// refresh reloads the deck tree, its counts and the tag list.
func (a *App) refresh(ctx context.Context) error {
	decks, err := a.db.Decks(ctx)
	if err != nil {
		return err
	}
	a.decks = decks
	direct, err := a.db.Counts(ctx, time.Now())
	if err != nil {
		return err
	}
	a.counts = store.SubtreeCounts(decks, direct)
	if a.tags, err = a.db.AllTags(ctx); err != nil {
		return err
	}
	return nil
}

func (a *App) firstReadyDeck() string {
	best, bestReady := "", 0
	for _, d := range a.decks {
		if c := a.counts[d.Path]; c.Ready() > bestReady {
			best, bestReady = d.Path, c.Ready()
		}
	}
	return best
}

func (a *App) totalReady() int {
	total := 0
	for _, d := range a.decks {
		if d.Parent == "" {
			total += a.counts[d.Path].Ready()
		}
	}
	return total
}

func (a *App) deckByPath(path string) *store.Deck {
	for _, d := range a.decks {
		if d.Path == path {
			return d
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Preferences

func (a *App) loadPrefs() {
	raw := a.db.Setting(context.Background(), "prefs", "")
	p := defaultPrefs()
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			p = defaultPrefs()
		}
	}
	a.pref = p
	a.cfg.Retention = p.Retention
	a.applyThemeSource()
}

func (a *App) savePrefs() {
	b, err := json.Marshal(a.pref)
	if err != nil {
		return
	}
	if err := a.db.SetSetting(context.Background(), "prefs", string(b)); err != nil {
		a.message = err.Error()
	}
	a.cfg.Retention = a.pref.Retention
	a.srv.Player.SetSpeed(a.pref.AudioSpeed)
	a.srv.Player.SetPreservesPitch(a.pref.PreservePitch)
	a.srv.Player.SetLoop(a.pref.LoopAudio)
	a.applyThemeSource()
	a.pushCard(false)
}

// savePrefsQuiet stores a preference that does not change what the card shows,
// so the page does not need another render.
func (a *App) savePrefsQuiet() {
	b, err := json.Marshal(a.pref)
	if err != nil {
		return
	}
	if err := a.db.SetSetting(context.Background(), "prefs", string(b)); err != nil {
		a.message = err.Error()
	}
	a.cfg.Retention = a.pref.Retention
}

func (a *App) applyThemeSource() {
	if !a.themeReady {
		return
	}
	switch a.pref.ThemeMode {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

// ---------------------------------------------------------------------------
// Theme

// themeFor builds the app's look from the system theme, so that light and dark
// both feel native while sharing one accent.
func (a *App) themeFor() *ui.Theme {
	dark := a.dark
	key := fmt.Sprintf("%v-%s", dark, a.pref.ThemeMode)
	if a.theme != nil && a.themeKey == key {
		return a.theme
	}
	base := ui.LightTheme()
	if dark {
		base = ui.DarkTheme()
	}
	t := *base
	accent := ui.Oklch(0.53, 0.155, 285)
	if dark {
		accent = ui.Oklch(0.72, 0.14, 288)
	}
	t = *t.WithAccent(accent)
	t.Radius = 9
	t.Spacing = 4
	t.FontSize = 13
	a.theme = &t
	a.themeKey = key
	return &t
}

// palette returns the colors the card page uses, so that the web view and the
// window around it look like one surface.
func (a *App) palette(t *ui.Theme) map[string]string {
	codeBg := t.Background.MixOklab(t.Text, 0.045)
	if t.Dark {
		codeBg = t.Background.MixOklab(ui.RGB(255, 255, 255), 0.05)
	}
	return map[string]string{
		"bg":      hex(t.Background),
		"fg":      hex(t.Text),
		"muted":   hex(t.TextMuted),
		"border":  hex(t.Border),
		"surface": hex(t.Border.MixOklab(t.Background, 0.85)),
		"accent":  hex(t.Accent),
		"code-bg": hex(codeBg),
		"code-fg": hex(t.Text),
	}
}

func hex(c ui.Color) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

func (a *App) themeName() string {
	if a.dark {
		return "dark"
	}
	return "light"
}

// ---------------------------------------------------------------------------
// The window

// Run shows the window and blocks until the app quits.
func (a *App) Run() error {
	var bootErr error
	mygo.App.WhenReady(func() {
		a.dark = mygo.Theme.IsDark()
		if err := a.openWindow(); err != nil {
			bootErr = err
			mygo.App.Quit()
		}
	})
	err := mygo.App.Run()
	if err == nil {
		err = bootErr
	}
	return err
}

func (a *App) openWindow() error {
	a.Win = mygo.NewWindow(mygo.WindowOptions{
		Title:     "Cadence",
		Width:     1240,
		Height:    830,
		MinWidth:  360,
		MinHeight: 520,
		StateKey:  "main",
		Content:   ui.View(a.view),
	})
	view, err := a.Win.NewWebView(mygo.WebViewOptions{
		URL: "card://localhost/",
		Page: mygo.PageOptions{
			// Card content is the user's, and some of it was imported: the
			// page may not call Go, open windows or navigate elsewhere.
			Untrusted: true,
		},
		BackgroundColor: hex(a.themeFor().Background),
	})
	if err != nil {
		return fmt.Errorf("app: card web view: %w", err)
	}
	a.themeReady = true
	a.applyThemeSource()
	a.cardView = view
	a.cardPage = view.Page()
	a.srv.Guard = func(r *http.Request) bool {
		return mygo.CallerPage(r.Context()) == a.cardPage
	}
	a.cardPage.OnDidFinishLoad(func() {
		mygo.RunOnMain(func() {
			if a.Win != nil {
				a.Win.Update(func() { a.pushCard(true) })
			}
		})
	})
	mygo.Theme.OnUpdated(func() {
		a.dark = mygo.Theme.IsDark()
		if a.Win != nil {
			a.Win.Update(func() { a.pushCard(true) })
		}
	})
	return a.Start()
}

// ---------------------------------------------------------------------------
// Frame

func (a *App) view(c *ui.Context) {
	// a.dark follows the desktop through Theme.OnUpdated: once the window has
	// a theme of its own, c.Theme() no longer reports the system's.
	t := a.themeFor()
	c.SetTheme(t)
	a.svc = c.Services()
	width, _ := c.Size()
	a.compact = width < compactWidth

	if a.compact {
		a.compactFrame(c, t)
	} else {
		// Dragging the divider between the sidebar and the screen.
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			a.sidebar(c, t)
			a.content(c, t)
		})
	}
	a.windowKeys(c)

	// The card page carries the palette; a change of appearance repaints it.
	if key := fmt.Sprintf("%v-%s", a.dark, hex(t.Background)); key != a.pushedTheme {
		a.pushedTheme = key
		if a.cardPage != nil {
			a.pushCard(true)
		}
	}
	if a.edit.Open {
		a.editorDialog(c, t)
	}
	a.providerDialog(c, t)
	a.aiSheetView(c, t)
	a.draftEditView(c, t)
	a.deckDialogView(c, t)
	a.deckDeleteView(c, t)
	if a.compact {
		a.deckSheetView(c, t)
	}
}

func (a *App) content(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Grow(1).Basis(0).FillHeight().Background(t.Background).Children(func() {
		switch a.route {
		case RouteStudy:
			a.reviewView(c, t)
		case RouteQuest:
			a.questView(c, t)
		case RouteBrowse:
			a.browserView(c, t)
		case RouteGenerate:
			a.generateView(c, t)
		case RouteStats:
			a.statsView(c, t)
		case RouteSettings:
			a.settingsView(c, t)
		}
	})
}

func (a *App) setRoute(r Route) {
	if a.route == r {
		return
	}
	a.route = r
	if r == RouteStats {
		a.loadStats()
	}
	if r == RouteBrowse && len(a.browse.Results) == 0 {
		a.search()
	}
	if r == RouteGenerate && a.ai != nil {
		g := &a.ai.gen
		if g.DeckPath == "" {
			g.DeckPath = a.deckPath
		}
		if g.Count == 0 {
			g.Count = 5
		}
	}
	a.pushCard(false)
}
