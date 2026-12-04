package app

import (
	"context"
	crand "crypto/rand"
	randhex "encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"openanki/internal/ai"
	"openanki/internal/llm"
	"openanki/internal/render"
	"openanki/internal/store"
)

// aiState is what the window remembers about the assistant: the settings, the
// panel under the current card, the provider form, and the drafts a model
// proposed and a person has not accepted yet.
type aiState struct {
	cfg  ai.Config
	keys *ai.Keys
	svc  *ai.Service

	panel aiPanel
	// cancel stops the stream in flight, when there is one.
	cancel context.CancelFunc
	// seq counts streams, so that a cancelled one cannot write over the
	// panel of a newer one.
	seq int

	dlg        aiDialog
	sheet      draftSheet
	gen        genState
	edit       draftEdit
	editTarget string            // which list the draft editor writes back to
	models     map[string]string // provider id → last test result
}

// aiPanel is the answer shown under the card being reviewed.
type aiPanel struct {
	// CardID ties the panel to a card: a new card starts a new panel.
	CardID string
	Kind   string // explain, variant, ask
	Label  string
	Busy   bool
	Text   string
	Err    string
	// Question is the follow-up field.
	Question string
	// History is the conversation to continue: the explanation and the
	// questions already asked.
	History []ai.Turn
}

// aiDialog is the provider form in the settings.
type aiDialog struct {
	Open bool
	ID   string // "" when adding
	Spec string // the catalogue entry it started from
	Kind string

	Label       string
	BaseURL     string
	Key         string
	KeyHint     string
	TextModel   string
	VisionModel string

	Err     string
	Testing bool
	TestMsg string
}

// draftSheet is the list a breakdown proposes, waiting to be added.
type draftSheet struct {
	Open     bool
	Title    string
	Note     string
	Busy     bool
	Err      string
	DeckPath string
	Drafts   []ai.Draft
	Keep     []bool
	// Why asks each row to show which prerequisite it fills.
	Why bool
}

// draftEdit is the small form that fixes one draft before it is saved.
type draftEdit struct {
	Open  bool
	Index int
	Type  int // 0 basic, 1 cloze
	Front string
	Back  string
	Text  string
}

// genState is the material-to-cards screen.
type genState struct {
	Source      string
	DeckPath    string
	Count       int
	Instruction string

	Image     []byte
	ImageName string
	ImageMIME string
	ImageEl   ui.ImageSource

	Busy bool
	Err  string
	Note string

	Drafts []ai.Draft
	Keep   []bool

	cancel context.CancelFunc
}

func newAIState(ctx context.Context, db *store.DB, dataDir string) *aiState {
	cfg := ai.Config{}
	if raw := db.Setting(ctx, "ai", ""); raw != "" {
		if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
			cfg = ai.Config{}
		}
	}
	cfg.Normalize()
	applyDeckDefaults(&cfg)
	keys := ai.NewKeys(dataDir)
	return &aiState{
		cfg:    cfg,
		keys:   keys,
		svc:    ai.New(cfg, keys),
		models: map[string]string{},
	}
}

// deckStudyDefaults are the study notes the decks that ship with the app come
// with. They are filled in at every start and never overwrite a note the user
// wrote for that deck, so the presets are there until they are replaced.
var deckStudyDefaults = map[string]string{
	"日语入门": "这是日语课。讲解用中文，例句用日语并标出假名读音；说到单词时给出音调（平板 / 头高 / 中高 / 尾高）和一个真实例句；不要把中文语序直接套进日语。",
	"唱歌技巧": "这是声乐课。讲解用中文，术语保留英文并给出中文译名；说到练习时给出具体步骤、时长和「做对了的标志」；说到健康问题时只讲警告信号和何时就医，不做诊断。",
	"学习资源": "这是资源导航。回答时优先推荐卡片里已经列出的免费资源，并说明它为什么适合初学者；不要推荐付费或无法核实的东西。",
}

func applyDeckDefaults(cfg *ai.Config) {
	for deck, note := range deckStudyDefaults {
		if strings.TrimSpace(cfg.Decks[deck]) != "" {
			continue
		}
		if cfg.Decks == nil {
			cfg.Decks = map[string]string{}
		}
		cfg.Decks[deck] = note
	}
}

// saveAIConfig stores the settings and hands them to the service.
func (a *App) saveAIConfig() {
	if a.ai == nil {
		return
	}
	a.ai.cfg.Normalize()
	a.ai.svc.SetConfig(a.ai.cfg)
	b, err := json.Marshal(a.ai.cfg)
	if err != nil {
		a.message = err.Error()
		return
	}
	if err := a.db.SetSetting(a.ctx, "ai", string(b)); err != nil {
		a.message = "保存 AI 设置失败：" + err.Error()
	}
}

// aiReady reports whether the AI entries should be shown at all. Everything AI
// stays out of the way of studying until a model is configured.
func (a *App) aiReady() bool {
	return a.ai != nil && a.ai.svc.Ready()
}

func (a *App) aiVisionReady() bool {
	return a.ai != nil && a.ai.svc.VisionReady()
}

// aiPromptFor is the study context of one deck.
func (a *App) aiPromptFor(deckPath string) ai.Prompt {
	if a.ai == nil {
		return ai.Prompt{}
	}
	return a.ai.cfg.PromptFor(deckPath)
}

// aiCardOf turns a stored card into the content a task talks about.
func aiCardOf(c store.Card) ai.Card {
	return ai.Card{
		Front: c.Front,
		Back:  c.Back,
		Text:  c.Text,
		Extra: c.Extra,
		Model: string(c.Model),
		Tags:  c.Tags,
	}
}

// ---------------------------------------------------------------------------
// The panel under the card

// syncAIPanel drops the panel when the card or the screen changed: an
// explanation belongs to one card.
func (a *App) syncAIPanel() {
	if a.ai == nil {
		return
	}
	card, ok := a.sess.current()
	if a.route != RouteStudy || !ok {
		if a.ai.panel.CardID != "" {
			a.aiStop()
			a.ai.panel = aiPanel{}
		}
		return
	}
	if a.ai.panel.CardID != "" && a.ai.panel.CardID != card.ID {
		a.aiStop()
		a.ai.panel = aiPanel{}
	}
}

// pushAI hands the panel to the card page.
func (a *App) pushAI() {
	if a.cardPage == nil || a.ai == nil {
		return
	}
	p := a.ai.panel
	state := map[string]any{"html": "", "streaming": false, "label": "", "error": ""}
	if p.Text != "" || p.Busy || p.Err != "" {
		html := ""
		if p.Text != "" {
			html = a.rnd.Markdown(p.Text)
		}
		if p.Busy {
			html += `<span class="ai-caret"></span>`
		}
		state["html"] = html
		state["streaming"] = p.Busy
		state["label"] = p.Label
		state["error"] = p.Err
	}
	b, err := json.Marshal(state)
	if err != nil {
		return
	}
	a.cardPage.Eval("window.cadence&&window.cadence.ai(" + string(b) + ")")
}

// aiStop cancels the stream in flight.
func (a *App) aiStop() {
	if a.ai != nil && a.ai.cancel != nil {
		a.ai.cancel()
		a.ai.cancel = nil
	}
}

// aiRun is one streamed task: what to call, and what to do with the result.
type aiRun struct {
	kind     string
	label    string
	prefix   string
	question string
	history  []ai.Turn
	fn       func(ctx context.Context, onDelta func(string)) (string, error)
}

// startAIStream runs a task off the main thread and pushes its text as it
// arrives. The card page re-renders only the assistant's block, so the card
// keeps its scroll and selection while the answer grows.
func (a *App) startAIStream(run aiRun) {
	card, ok := a.sess.current()
	if !ok || a.ai == nil {
		return
	}
	a.aiStop()
	ctx, cancel := context.WithCancel(a.ctx)
	a.ai.cancel = cancel
	a.ai.seq++
	seq := a.ai.seq

	cardID := card.ID
	a.ai.panel = aiPanel{
		CardID: cardID,
		Kind:   run.kind,
		Label:  run.label,
		Busy:   true,
		Text:   run.prefix,
	}
	a.pushAI()

	win := a.Win
	var buf strings.Builder
	last := time.Time{}
	onDelta := func(d string) {
		buf.WriteString(d)
		now := time.Now()
		if now.Sub(last) < 70*time.Millisecond {
			return
		}
		last = now
		snapshot := buf.String()
		if win == nil {
			return
		}
		win.Update(func() {
			if a.ai == nil || a.ai.seq != seq || a.ai.panel.CardID != cardID {
				return
			}
			a.ai.panel.Text = run.prefix + snapshot
			a.pushAI()
		})
	}

	go func() {
		text, err := run.fn(ctx, onDelta)
		cancel()
		if win == nil {
			return
		}
		win.Update(func() {
			if a.ai == nil || a.ai.seq != seq || a.ai.panel.CardID != cardID {
				return
			}
			a.ai.cancel = nil
			a.ai.panel.Busy = false
			if err != nil {
				if errors.Is(err, llm.ErrCanceled) || errors.Is(err, context.Canceled) {
					a.ai.panel.Label = run.label
					a.pushAI()
					return
				}
				a.ai.panel.Err = err.Error()
				a.pushAI()
				return
			}
			if text != "" {
				a.ai.panel.Text = run.prefix + text
			}
			if run.question != "" {
				hist := append([]ai.Turn{}, run.history...)
				hist = append(hist,
					ai.Turn{Role: llm.RoleUser, Text: run.question},
					ai.Turn{Role: llm.RoleAssistant, Text: text},
				)
				a.ai.panel.History = hist
			}
			a.pushAI()
		})
	}()
}

// aiExplain streams a full explanation of the card on screen.
func (a *App) aiExplain() {
	card, ok := a.sess.current()
	if !ok || !a.aiReady() {
		return
	}
	a.startAIStream(aiRun{
		kind:  "explain",
		label: "讲透这个知识点",
		fn: func(ctx context.Context, onDelta func(string)) (string, error) {
			return a.ai.svc.Explain(ctx, aiCardOf(card), a.aiPromptFor(card.DeckPath), onDelta)
		},
	})
}

// aiVariant asks the same idea a different way.
func (a *App) aiVariant() {
	card, ok := a.sess.current()
	if !ok || !a.aiReady() {
		return
	}
	a.startAIStream(aiRun{
		kind:  "variant",
		label: "换个角度考我",
		fn: func(ctx context.Context, onDelta func(string)) (string, error) {
			return a.ai.svc.Variant(ctx, aiCardOf(card), a.aiPromptFor(card.DeckPath), onDelta)
		},
	})
}

// aiFollow asks a question about the card, keeping the explanation in context.
func (a *App) aiFollow() {
	card, ok := a.sess.current()
	q := ""
	if ok && a.ai != nil {
		q = strings.TrimSpace(a.ai.panel.Question)
	}
	if !ok || q == "" || a.ai.panel.Busy {
		return
	}
	history := append([]ai.Turn{}, a.ai.panel.History...)
	if len(history) == 0 {
		history = []ai.Turn{{Role: llm.RoleUser, Text: ai.ExplainAsk}}
		history = append(history, ai.Turn{Role: llm.RoleAssistant, Text: a.ai.panel.Text})
	}
	a.ai.panel.Question = ""
	a.startAIStream(aiRun{
		kind:     "ask",
		label:    "追问",
		prefix:   a.ai.panel.Text + "\n\n---\n\n**问：" + q + "**\n\n",
		question: q,
		history:  history,
		fn: func(ctx context.Context, onDelta func(string)) (string, error) {
			return a.ai.svc.Follow(ctx, aiCardOf(card), a.aiPromptFor(card.DeckPath), history, q, onDelta)
		},
	})
}

// aiBreakDown proposes the prerequisites the card is missing, and shows them
// for confirmation: nothing is added to a deck without the user saying so.
func (a *App) aiBreakDown() {
	card, ok := a.sess.current()
	if !ok || !a.aiReady() || a.ai.sheet.Open {
		return
	}
	a.ai.sheet = draftSheet{
		Open:     true,
		Title:    "拆解前置基础",
		Note:     "从这张卡片往前退一步：这些是它最可能缺的基础。确认后再加入牌组。",
		Busy:     true,
		DeckPath: card.DeckPath,
		Why:      true,
	}
	win := a.Win
	go func() {
		drafts, err := a.ai.svc.BreakDown(a.ctx, aiCardOf(card), a.aiPromptFor(card.DeckPath))
		if win == nil {
			return
		}
		win.Update(func() {
			a.ai.sheet.Busy = false
			if err != nil {
				a.ai.sheet.Err = err.Error()
				return
			}
			if len(drafts) == 0 {
				a.ai.sheet.Err = "没有找到更简单的前置，可能这张卡片本身已经足够原子。"
				return
			}
			a.ai.sheet.Drafts = drafts
			a.ai.sheet.Keep = make([]bool, len(drafts))
			for i := range a.ai.sheet.Keep {
				a.ai.sheet.Keep[i] = true
			}
		})
	}()
}

// addDrafts saves the checked drafts of the sheet as notes in the deck.
func (a *App) addDrafts() {
	deck := a.deckByPath(a.ai.sheet.DeckPath)
	if deck == nil {
		a.ai.sheet.Err = "请选择一张牌组"
		return
	}
	n := 0
	for i, d := range a.ai.sheet.Drafts {
		if i < len(a.ai.sheet.Keep) && !a.ai.sheet.Keep[i] {
			continue
		}
		if err := a.saveDraft(d, deck.ID); err != nil {
			a.ai.sheet.Err = "保存失败：" + err.Error()
			return
		}
		n++
	}
	if n == 0 {
		a.ai.sheet.Err = "至少选一张卡片"
		return
	}
	a.ai.sheet.Open = false
	a.refresh(a.ctx)
	a.message = "已加入 " + strconv.Itoa(n) + " 张基础卡片"
}

// saveDraft writes one draft as a note.
func (a *App) saveDraft(d ai.Draft, deckID string) error {
	note := store.Note{Deck: deckID, Tags: d.Tags}
	if d.Type == "cloze" {
		note.Model = render.Cloze
		note.Text = d.Text
	} else {
		note.Model = render.Basic
		note.Front = d.Front
		note.Back = d.Back
	}
	return a.db.SaveNote(a.ctx, &note)
}

// newProviderID makes a short, stable id for a provider entry.
func newProviderID() string {
	var b [6]byte
	if _, err := crand.Read(b[:]); err != nil {
		return "p" + strconv.FormatInt(time.Now().UnixNano()%1000000, 10)
	}
	return "p" + randhex.EncodeToString(b[:])
}
