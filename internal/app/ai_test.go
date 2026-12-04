package app

import (
	"context"
	"path/filepath"
	"testing"

	"openanki/internal/ai"
	"openanki/internal/sched"
	"openanki/internal/store"
)

// TestSaveDraftWritesNotes checks the bridge from a proposed draft to a stored
// note: a cloze keeps its text, a basic card its two sides, and tags travel.
func TestSaveDraftWritesNotes(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(ctx, filepath.Join(dir, "app.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	deck, err := db.CreateDeck(ctx, "", "物理")
	if err != nil {
		t.Fatalf("deck: %v", err)
	}
	a := &App{ctx: ctx, db: db}

	if err := a.saveDraft(ai.Draft{
		Type:  "basic",
		Front: "折射率 n 的物理含义是什么？",
		Back:  "光在真空中的速度与在该介质中速度之比。",
		Tags:  []string{"光学"},
	}, deck.ID); err != nil {
		t.Fatalf("save basic: %v", err)
	}
	if err := a.saveDraft(ai.Draft{
		Type: "cloze",
		Text: "斯涅尔定律：$n_1\\sin\\theta_1 = {{c1::n_2\\sin\\theta_2}}$。",
	}, deck.ID); err != nil {
		t.Fatalf("save cloze: %v", err)
	}

	rows, err := db.Notes(ctx, store.Query{DeckPath: "物理"})
	if err != nil {
		t.Fatalf("notes: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("notes = %d", len(rows))
	}
	var basic, cloze bool
	for _, n := range rows {
		switch string(n.Model) {
		case "basic":
			basic = n.Front != "" && n.Back != "" && len(n.Tags) == 1 && n.Tags[0] == "光学"
		case "cloze":
			cloze = n.Text != "" && n.Front == ""
		}
	}
	if !basic || !cloze {
		t.Fatalf("stored notes do not match the drafts: %+v", rows)
	}
}

// TestSyncAIPanelFollowsTheCard checks that an explanation never survives the
// card it explains.
func TestSyncAIPanelFollowsTheCard(t *testing.T) {
	a := &App{ctx: context.Background()}
	cfg := ai.Config{}
	a.ai = &aiState{cfg: cfg, svc: ai.New(cfg, nil)}
	a.route = RouteStudy
	a.sess = Session{Cards: []store.Card{
		{Card: sched.Card{ID: "c1"}},
		{Card: sched.Card{ID: "c2"}},
	}}
	a.ai.panel = aiPanel{CardID: "c1", Text: "关于第一张卡的解释"}

	// The same card keeps its panel.
	a.syncAIPanel()
	if a.ai.panel.CardID != "c1" {
		t.Fatalf("panel lost on the same card: %+v", a.ai.panel)
	}

	// Another card starts clean.
	a.sess.Index = 1
	a.syncAIPanel()
	if a.ai.panel.CardID != "" || a.ai.panel.Text != "" {
		t.Fatalf("panel followed the wrong card: %+v", a.ai.panel)
	}

	// So does another screen.
	a.ai.panel = aiPanel{CardID: "c2", Text: "解释"}
	a.route = RouteBrowse
	a.syncAIPanel()
	if a.ai.panel.CardID != "" {
		t.Fatalf("panel survived a change of screen: %+v", a.ai.panel)
	}
}
