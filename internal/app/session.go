package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"openanki/internal/fsrs"
	"openanki/internal/game"
	"openanki/internal/media"
	"openanki/internal/render"
	"openanki/internal/sched"
	"openanki/internal/store"
)

// Session is one run through the cards that are ready.
type Session struct {
	DeckPath string
	Cards    []store.Card
	Index    int
	Revealed bool
	Loading  bool
	Started  time.Time
	Shown    time.Time
	Answered int
	Again    int
	// Fails counts the Again ratings of each card in this run, so that a
	// card forgotten twice today can be broken down even before it has
	// lapsed as a review card.
	Fails map[string]int
	// Seen and Watering count distinct cards completed in this run. Undo and
	// restarting the queue keep them so a card cannot farm the same reward
	// twice; only loading a new run starts them over.
	Seen     map[string]bool
	Watering int
	// LastReward is the most recent graded card's outcome. BloomAt marks the
	// newest flower's opening; the review footer uses both for short-lived
	// feedback without storing another source of truth.
	LastReward   game.AnswerOutcome
	LastRewardAt time.Time
	BloomAt      time.Time
	Undo         []undoEntry
}

type undoEntry struct {
	Card     store.Card
	ReviewID int64
	Index    int
}

// current returns the card on screen.
func (s *Session) current() (store.Card, bool) {
	if s.Index < 0 || s.Index >= len(s.Cards) {
		return store.Card{}, false
	}
	return s.Cards[s.Index], true
}

// done reports whether every card of the session has been answered.
func (s *Session) done() bool { return !s.Loading && s.Index >= len(s.Cards) }

// loadSession fills the queue for the current deck. It runs on the main thread
// because the view needs the result in the same frame; the queries are indexed
// and return a few hundred rows at most.
func (a *App) loadSession() {
	if a.deckPath == "" {
		a.sess = Session{}
		a.pushCard(false)
		return
	}
	cards, err := a.db.BuildQueue(a.ctx, a.deckPath, time.Now(), a.pref.NewPerDay)
	if err != nil {
		a.message = "读取队列失败：" + err.Error()
		a.sess = Session{DeckPath: a.deckPath}
		return
	}
	a.sess = Session{
		DeckPath: a.deckPath,
		Cards:    cards,
		Started:  time.Now(),
		Shown:    time.Now(),
		Fails:    map[string]int{},
		Seen:     map[string]bool{},
	}
	a.pushCard(false)
}

// reloadSession rebuilds the queue off the main thread, for a deck chosen from
// the sidebar.
func (a *App) reloadSession() {
	if a.deckPath == "" {
		a.sess = Session{}
		a.pushCard(false)
		return
	}
	a.sess.Loading = true
	a.sess.DeckPath = a.deckPath
	path := a.deckPath
	newLimit := a.pref.NewPerDay
	win := a.Win
	go func() {
		cards, err := a.db.BuildQueue(a.ctx, path, time.Now(), newLimit)
		win.Update(func() {
			a.sess.Loading = false
			if err != nil {
				a.message = "读取队列失败：" + err.Error()
				return
			}
			a.sess = Session{
				DeckPath: path, Cards: cards,
				Started: time.Now(), Shown: time.Now(),
				Fails: map[string]int{},
				Seen:  map[string]bool{},
			}
			a.pushCard(false)
		})
	}()
}

// openDeck studies a deck.
func (a *App) openDeck(path string) {
	a.deckPath = path
	a.route = RouteStudy
	a.reloadSession()
}

// flip turns the card over.
func (a *App) flip() {
	if _, ok := a.sess.current(); !ok || a.sess.Revealed || a.route != RouteStudy {
		return
	}
	a.sess.Revealed = true
	a.sess.Shown = time.Now()
	a.pushCard(false)
}

// grade answers the card and moves on. The write happens on a goroutine; the
// screen keeps painting meanwhile.
func (a *App) grade(r fsrs.Rating) {
	if a.route != RouteStudy || a.busy || !a.sess.Revealed {
		return
	}
	card, ok := a.sess.current()
	if !ok {
		return
	}
	now := time.Now()
	after := a.cfg.Answer(card.Card, r, now)
	spent := now.Sub(a.sess.Shown)
	if spent < 0 {
		spent = 0
	}
	index := a.sess.Index
	answerCtx := sessionAnswerContext(&a.sess, card.Card, r, now)
	a.busy = true
	win := a.Win
	go func() {
		id, err := a.db.AnswerCard(a.ctx, card.Card, after, r, spent, now)
		win.Update(func() {
			a.busy = false
			if err != nil {
				a.message = "保存失败：" + err.Error()
				return
			}
			a.sess.Undo = append(a.sess.Undo, undoEntry{Card: card, ReviewID: id, Index: index})
			a.sess.Answered++
			if a.game != nil {
				out := a.game.RecordAnswerWithContextAt(r, answerCtx, now)
				a.sess.LastReward = out
				shownAt := time.Now()
				if out.Repeat {
					a.sess.LastRewardAt = time.Time{}
					a.sess.BloomAt = time.Time{}
				} else {
					a.sess.LastRewardAt = shownAt
					if answerCtx.UniqueCard {
						a.sess.BloomAt = shownAt
					}
				}
				a.message = a.questOutcomeMessage(out)
				a.playQuestSFX(out)
			}
			if answerCtx.UniqueCard {
				if a.sess.Seen == nil {
					a.sess.Seen = map[string]bool{}
				}
				a.sess.Seen[card.ID] = true
				a.sess.Watering = answerCtx.Watering
			}
			if r == fsrs.Again {
				a.sess.Again++
				if a.sess.Fails == nil {
					a.sess.Fails = map[string]int{}
				}
				a.sess.Fails[card.ID]++
			}
			a.sess.Index++
			a.sess.Revealed = false
			a.sess.Shown = time.Now()
			a.refreshCounts()
			a.pushCard(false)
			// Keep the keyboard on the card: a pressed button would otherwise
			// hold Space for itself.
			if a.cardView != nil {
				a.cardView.Focus()
			}
		})
	}()
}

// sessionAnswerContext describes what reward rules apply to one answer. It
// does not mutate the session; grade commits Seen/Watering only after the
// database write succeeds.
func sessionAnswerContext(s *Session, card sched.Card, r fsrs.Rating, now time.Time) game.AnswerContext {
	unique := s.Seen == nil || !s.Seen[card.ID]
	watering := s.Watering
	if unique {
		watering++
	}
	return game.AnswerContext{
		UniqueCard: unique,
		Due:        card.State == sched.Review && !card.Due.After(now),
		Recovering: card.State == sched.Relearning && r != fsrs.Again,
		Watering:   watering,
	}
}

func wateringFever(watering int) bool { return watering >= game.FeverWateringThreshold }

// undo restores the card answered last.
func (a *App) undo() {
	if a.busy || len(a.sess.Undo) == 0 {
		return
	}
	last := a.sess.Undo[len(a.sess.Undo)-1]
	a.sess.Undo = a.sess.Undo[:len(a.sess.Undo)-1]
	a.busy = true
	win := a.Win
	go func() {
		err := a.db.UndoAnswer(a.ctx, last.ReviewID, last.Card.Card)
		win.Update(func() {
			a.busy = false
			if err != nil {
				a.message = "撤销失败：" + err.Error()
				return
			}
			if last.Index < len(a.sess.Cards) {
				a.sess.Cards[last.Index] = last.Card
			}
			a.sess.Index = last.Index
			a.sess.Revealed = true
			a.sess.Shown = time.Now()
			if a.sess.Answered > 0 {
				a.sess.Answered--
			}
			a.sess.LastRewardAt = time.Time{}
			a.sess.BloomAt = time.Time{}
			a.refreshCounts()
			a.pushCard(false)
		})
	}()
}

// refreshCounts reloads the sidebar's badges and the day's numbers after a
// card moved.
func (a *App) refreshCounts() {
	if err := a.refresh(a.ctx); err != nil {
		a.message = err.Error()
	}
	if today, err := a.db.StudyToday(a.ctx, time.Now()); err == nil {
		a.stats.Today = today
	}
}

// fails is how many times the current card has been rated Again in this run.
func (a *App) fails(id string) int {
	if a.sess.Fails == nil {
		return 0
	}
	return a.sess.Fails[id]
}

// preview returns the four waits the rating buttons will show.
func (a *App) preview() [4]time.Duration {
	card, ok := a.sess.current()
	if !ok {
		return [4]time.Duration{}
	}
	return a.cfg.Preview(card.Card, time.Now())
}

// handleKey runs a review command by name. The card page forwards the keys it
// receives while it holds the keyboard, so the flow never breaks when the user
// clicked the card.
func (a *App) handleKey(key string) {
	switch key {
	case "space", "enter":
		if a.route == RouteStudy {
			a.flip()
		}
	case "1", "2", "3", "4":
		if a.route == RouteStudy {
			a.grade(fsrs.Rating(key[0] - '0'))
		}
	case "u":
		a.undo()
	case "e":
		a.editCurrent()
	case "r":
		a.replayAudio()
	case "l":
		a.toggleLoop()
	case "q":
		if a.route != RouteQuest {
			a.setRoute(RouteQuest)
		}
	case "escape":
		if a.route != RouteStudy {
			a.setRoute(RouteStudy)
		}
	}
}

// ---------------------------------------------------------------------------
// The card's sound

// sideNote is the note of the card on screen, for anything that reads content
// without rendering it.
func (a *App) sideNote() (render.Note, render.Side, bool) {
	card, ok := a.sess.current()
	if !ok {
		return render.Note{}, render.Question, false
	}
	side := render.Question
	if a.sess.Revealed {
		side = render.Answer
	}
	return render.Note{
		Model: card.Model,
		Front: card.Front,
		Back:  card.Back,
		Text:  card.Text,
		Extra: card.Extra,
	}, side, true
}

// cardHasAudio reports whether the side on screen plays anything.
func (a *App) cardHasAudio() bool {
	n, side, ok := a.sideNote()
	if !ok {
		return false
	}
	return len(render.AudioFiles(n, side)) > 0
}

// playCardAudio plays the sounds of the side on screen, in order.
func (a *App) playCardAudio() error {
	n, side, ok := a.sideNote()
	if !ok {
		return nil
	}
	names := render.AudioFiles(n, side)
	if len(names) == 0 {
		return nil
	}
	return a.srv.Player.PlayAll(names)
}

// replayAudio plays the card's sound again, at a keystroke.
func (a *App) replayAudio() {
	if a.route != RouteStudy {
		return
	}
	if err := a.playCardAudio(); err != nil {
		a.message = err.Error()
	}
}

// toggleLoop turns repeating a card's sound on and off.
func (a *App) toggleLoop() {
	a.pref.LoopAudio = !a.pref.LoopAudio
	a.savePrefsQuiet()
	a.srv.Player.SetLoop(a.pref.LoopAudio)
	if a.pref.LoopAudio {
		a.message = "循环播放：开"
	} else {
		a.message = "循环播放：关"
	}
}

// autoPlay starts a card's sound when the card on screen changes: a new card,
// or the answer side of the one being studied. Anything still playing from
// the card before stops, so a repeating exercise never runs on into the next
// card.
func (a *App) autoPlay() {
	if a.route != RouteStudy {
		a.srv.Player.Stop()
		a.audioSig = ""
		return
	}
	card, ok := a.sess.current()
	if !ok {
		a.srv.Player.Stop()
		a.audioSig = ""
		return
	}
	sig := fmt.Sprintf("%s|%v", card.ID, a.sess.Revealed)
	if sig == a.audioSig {
		return
	}
	a.audioSig = sig
	n, side, _ := a.sideNote()
	names := render.AudioFiles(n, side)
	if !a.pref.AutoPlay || len(names) == 0 {
		a.srv.Player.Stop()
		return
	}
	if err := a.srv.Player.PlayAll(names); err != nil {
		a.message = err.Error()
	}
}

// ---------------------------------------------------------------------------
// What the card page shows

// pushCard renders the current card and hands it to the web view. quiet keeps
// the sequence number, so a theme change does not replay the entrance.
func (a *App) pushCard(quiet bool) {
	// An explanation belongs to one card: a new card, or another screen,
	// starts with a clean panel.
	a.syncAIPanel()
	html := a.currentHTML()
	payload := &media.Payload{
		HTML:   html,
		Theme:  a.themeName(),
		Colors: a.palette(a.themeFor()),
		Empty:  html == "",
		Speech: a.srv.SpeechAvailable(),
	}
	a.srv.SetPayload(payload, quiet)
	if a.cardPage == nil {
		return
	}
	a.cardPage.Eval("window.cadence&&window.cadence.show(" + a.srv.PayloadJSON() + ")")
	a.pushAI()
	a.autoPlay()
}

// currentHTML renders whichever card the current screen is about.
func (a *App) currentHTML() string {
	switch a.route {
	case RouteStudy:
		card, ok := a.sess.current()
		if !ok {
			return a.emptyCardHTML()
		}
		return a.renderCard(card, a.sess.Revealed)
	case RouteBrowse:
		if a.browse.Selected < 0 || a.browse.Selected >= len(a.browse.Results) {
			return a.emptyHTML("没有选中的卡片", "从左侧挑一张，或者新建一张。")
		}
		row := a.browse.Results[a.browse.Selected]
		card := a.browse.card
		return a.renderNote(row.Note, card.Ordinal, render.Side(a.pref.BrowserSide))
	default:
		return ""
	}
}

func (a *App) renderCard(card store.Card, revealed bool) string {
	side := render.Question
	if revealed {
		side = render.Answer
	}
	return a.rnd.Card(render.Note{
		Model:   card.Model,
		Front:   card.Front,
		Back:    card.Back,
		Text:    card.Text,
		Extra:   card.Extra,
		Ordinal: card.Ordinal,
	}, side)
}

func (a *App) renderNote(n store.Note, ordinal int, side render.Side) string {
	return a.rnd.Card(render.Note{
		Model:   n.Model,
		Front:   n.Front,
		Back:    n.Back,
		Text:    n.Text,
		Extra:   n.Extra,
		Ordinal: ordinal,
	}, side)
}

func (a *App) emptyCardHTML() string {
	if a.sess.Loading {
		return `<div class="empty">正在准备卡片…</div>`
	}
	if a.sess.done() && len(a.sess.Cards) > 0 {
		return fmt.Sprintf(
			`<div class="empty" style="line-height:1.9">`+
				`<div style="font-size:1.5em;font-weight:600;color:inherit;margin-bottom:.4em">今天的这一轮完成了</div>`+
				`<div>共回答 %d 张，其中 %d 张需要重来。</div>`+
				`<div style="opacity:.75;margin-top:.6em">休息一下，到期的卡片会在该出现的时候回来。</div>`+
				`</div>`, a.sess.Answered, a.sess.Again)
	}
	if len(a.sess.Cards) == 0 {
		return a.emptyHTML("这个牌组现在没有要复习的卡片", "新增内容，或者换一个牌组。")
	}
	return a.emptyHTML("准备中", "")
}

func (a *App) emptyHTML(title, body string) string {
	return fmt.Sprintf(`<div class="empty"><div style="font-size:1.15em;font-weight:600;margin-bottom:.35em">%s</div><div>%s</div></div>`, title, body)
}

// windowKeys binds the review keys to the window, so that they work whenever
// the native interface has the keyboard. While the card page has it, the page
// forwards the same keys through the protocol handler.
func (a *App) windowKeys(c *ui.Context) {
	if c.FocusTakesText() {
		return
	}
	if c.Shortcut(0, ui.KeySpace) || c.Shortcut(0, ui.KeyEnter) {
		if a.route == RouteStudy {
			a.flip()
		}
	}
	for i, key := range []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4} {
		if c.Shortcut(0, key) && a.route == RouteStudy {
			a.grade(fsrs.Rating(i + 1))
		}
	}
	if c.Shortcut(0, ui.KeyU) || c.Shortcut(ui.Cmd, ui.KeyZ) {
		a.undo()
	}
	if c.Shortcut(0, ui.KeyE) {
		a.editCurrent()
	}
	if c.Shortcut(0, ui.KeyR) {
		a.replayAudio()
	}
	if c.Shortcut(0, ui.KeyL) {
		a.toggleLoop()
	}
	if c.Shortcut(0, ui.KeyQ) && !c.FocusTakesText() {
		a.setRoute(RouteQuest)
	}
	if c.Shortcut(ui.Cmd, ui.KeyK) {
		a.setRoute(RouteBrowse)
		a.searchFocus = true
	}
	if c.Shortcut(ui.Cmd, ui.KeyF) {
		a.setRoute(RouteBrowse)
		a.searchFocus = true
	}
}
