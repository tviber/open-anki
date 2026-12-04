package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"openanki/internal/fsrs"
	"openanki/internal/render"
	"openanki/internal/sched"
)

func testDB(t *testing.T) *DB {
	t.Helper()
	dir := t.TempDir()
	db, err := Open(context.Background(), filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestSeedFillsEmptyDatabase(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	media := filepath.Join(t.TempDir(), "media")
	if err := db.Seed(ctx, media); err != nil {
		t.Fatalf("seed: %v", err)
	}
	decks, err := db.Decks(ctx)
	if err != nil {
		t.Fatalf("decks: %v", err)
	}
	if len(decks) < 6 {
		t.Errorf("seeded %d decks, want at least 6", len(decks))
	}
	totals, err := db.Totals(ctx)
	if err != nil {
		t.Fatalf("totals: %v", err)
	}
	if totals.Cards < 15 || totals.Notes < 15 {
		t.Errorf("totals = %+v, want a full demo collection", totals)
	}
	// Seeding twice must not duplicate anything.
	if err := db.Seed(ctx, media); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	again, _ := db.Totals(ctx)
	if again.Cards != totals.Cards {
		t.Errorf("reseed changed the collection: %d -> %d cards", totals.Cards, again.Cards)
	}
}

func TestClozeMakesOneCardPerOrdinal(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	deck, err := db.CreateDeck(ctx, "", "Cloze")
	if err != nil {
		t.Fatalf("deck: %v", err)
	}
	n := &Note{
		Deck:  deck.ID,
		Model: render.Cloze,
		Text:  "{{c1::one}} and {{c2::two}} and {{c3::three}}",
	}
	if err := db.SaveNote(ctx, n); err != nil {
		t.Fatalf("save: %v", err)
	}
	cards, err := db.CardsOfNote(ctx, n.ID)
	if err != nil {
		t.Fatalf("cards: %v", err)
	}
	if len(cards) != 3 {
		t.Fatalf("got %d cards, want 3", len(cards))
	}
	// Removing a cloze removes its card but keeps the others' scheduling.
	n.Text = "{{c1::one}} and {{c2::two}}"
	if err := db.SaveNote(ctx, n); err != nil {
		t.Fatalf("resave: %v", err)
	}
	cards, _ = db.CardsOfNote(ctx, n.ID)
	if len(cards) != 2 {
		t.Errorf("got %d cards after dropping a cloze, want 2", len(cards))
	}
}

func TestAnswerMovesCardAndRecordsReview(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	deck, _ := db.CreateDeck(ctx, "", "Study")
	n := &Note{Deck: deck.ID, Model: render.Basic, Front: "q", Back: "a"}
	if err := db.SaveNote(ctx, n); err != nil {
		t.Fatalf("save: %v", err)
	}
	queue, err := db.BuildQueue(ctx, deck.Path, time.Now(), 10)
	if err != nil {
		t.Fatalf("queue: %v", err)
	}
	if len(queue) != 1 {
		t.Fatalf("queue = %d cards, want 1", len(queue))
	}
	card := queue[0]
	if card.State != sched.New {
		t.Errorf("new card state = %v", card.State)
	}

	cfg := sched.DefaultConfig()
	now := time.Now()
	after := cfg.Answer(card.Card, fsrs.Good, now)
	id, err := db.AnswerCard(ctx, card.Card, after, fsrs.Good, 2*time.Second, now)
	if err != nil {
		t.Fatalf("answer: %v", err)
	}
	if id == 0 {
		t.Fatal("no review id")
	}

	stored, err := db.CardByID(ctx, card.ID)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if stored.State != sched.Review || stored.Reps != 1 {
		t.Errorf("stored card = %+v, want review with one rep", stored.Card)
	}
	if got := stored.Due.Sub(now); got < 23*time.Hour {
		t.Errorf("graduated interval = %v, want days", got)
	}

	today, err := db.StudyToday(ctx, now)
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	if today.Reviews != 1 || today.New != 1 || today.Accuracy != 1 {
		t.Errorf("today = %+v", today)
	}

	// Undo restores the card and deletes the review.
	if err := db.UndoAnswer(ctx, id, card.Card); err != nil {
		t.Fatalf("undo: %v", err)
	}
	restored, _ := db.CardByID(ctx, card.ID)
	if restored.State != sched.New || restored.Reps != 0 {
		t.Errorf("after undo = %+v, want a new card", restored.Card)
	}
	today, _ = db.StudyToday(ctx, now)
	if today.Reviews != 0 {
		t.Errorf("review survived undo: %+v", today)
	}
}

func TestSearchAndTags(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	deck, _ := db.CreateDeck(ctx, "", "Lang")
	sub, _ := db.CreateDeck(ctx, "Lang", "Japanese")
	for _, n := range []*Note{
		{Deck: deck.ID, Model: render.Basic, Front: "hello", Back: "world", Tags: []string{"english"}},
		{Deck: sub.ID, Model: render.Basic, Front: "こんにちは", Back: "hello", Tags: []string{"japanese", "greeting"}},
	} {
		if err := db.SaveNote(ctx, n); err != nil {
			t.Fatalf("save: %v", err)
		}
	}

	all, err := db.Notes(ctx, Query{})
	if err != nil {
		t.Fatalf("notes: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("got %d notes, want 2", len(all))
	}

	sub2, err := db.Notes(ctx, Query{DeckPath: "Lang"})
	if err != nil || len(sub2) != 2 {
		t.Errorf("deck subtree = %d notes (err %v), want 2", len(sub2), err)
	}
	tagged, err := db.Notes(ctx, ParseQuery("tag:greeting"))
	if err != nil || len(tagged) != 1 {
		t.Errorf("tag filter = %d notes (err %v), want 1", len(tagged), err)
	}
	excluded, err := db.Notes(ctx, ParseQuery("-tag:english"))
	if err != nil || len(excluded) != 1 {
		t.Errorf("negated tag = %d notes (err %v), want 1", len(excluded), err)
	}
	text, err := db.Notes(ctx, ParseQuery("hello"))
	if err != nil || len(text) != 2 {
		t.Errorf("text search = %d notes (err %v), want 2", len(text), err)
	}
}

func TestRenameDeckMovesSubtree(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	parent, _ := db.CreateDeck(ctx, "", "A")
	child, _ := db.CreateDeck(ctx, "A", "B")
	grand, _ := db.CreateDeck(ctx, "A::B", "C")
	if child.Path != "A::B" || grand.Path != "A::B::C" {
		t.Fatalf("paths = %q %q", child.Path, grand.Path)
	}
	if err := db.RenameDeck(ctx, parent.ID, "Z"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	moved, err := db.DeckByPath(ctx, "Z::B::C")
	if err != nil || moved == nil {
		t.Fatalf("subtree did not move (err %v)", err)
	}
}

func TestStatsShapes(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	now := time.Now()
	heat, err := db.Heatmap(ctx, 30, now)
	if err != nil {
		t.Fatalf("heatmap: %v", err)
	}
	if len(heat) < 30 {
		t.Errorf("heatmap has %d days, want at least 30", len(heat))
	}
	forecast, err := db.Forecast(ctx, 14, now)
	if err != nil {
		t.Fatalf("forecast: %v", err)
	}
	if len(forecast) != 14 {
		t.Errorf("forecast = %d days, want 14", len(forecast))
	}
	curve, err := db.MemoryCurve(ctx)
	if err != nil {
		t.Fatalf("curve: %v", err)
	}
	if len(curve) != 0 {
		t.Errorf("empty database has a curve of %d points", len(curve))
	}
}

func TestSubtreeCountsAddUp(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	parent, _ := db.CreateDeck(ctx, "", "P")
	mid, _ := db.CreateDeck(ctx, "P", "M")
	leaf, _ := db.CreateDeck(ctx, "P::M", "L")
	for _, deck := range []*Deck{parent, mid, leaf} {
		if err := db.SaveNote(ctx, &Note{Deck: deck.ID, Model: render.Basic, Front: "q", Back: "a"}); err != nil {
			t.Fatalf("save: %v", err)
		}
	}
	decks, _ := db.Decks(ctx)
	direct, err := db.Counts(ctx, time.Now())
	if err != nil {
		t.Fatalf("counts: %v", err)
	}
	totals := SubtreeCounts(decks, direct)
	if got := totals["P"].Total; got != 3 {
		t.Errorf("root subtree = %d cards, want 3", got)
	}
	if got := totals["P::M"].Total; got != 2 {
		t.Errorf("middle subtree = %d cards, want 2", got)
	}
	if got := totals["P::M::L"].Total; got != 1 {
		t.Errorf("leaf = %d cards, want 1", got)
	}
}
