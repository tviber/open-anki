package store

import (
	"archive/zip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"

	"openanki/internal/render"
)

func seedSmall(t *testing.T) *DB {
	t.Helper()
	db := testDB(t)
	ctx := context.Background()
	deck, err := db.CreateDeck(ctx, "", "Lang")
	if err != nil {
		t.Fatalf("deck: %v", err)
	}
	sub, _ := db.CreateDeck(ctx, "Lang", "Japanese")
	for _, n := range []*Note{
		{Deck: deck.ID, Model: render.Basic, Front: "hello", Back: "world", Tags: []string{"english"}},
		{Deck: sub.ID, Model: render.Cloze, Text: "{{c1::こんにちは}} means hello", Tags: []string{"japanese"}},
	} {
		if err := db.SaveNote(ctx, n); err != nil {
			t.Fatalf("save: %v", err)
		}
	}
	return db
}

func TestJSONRoundTrip(t *testing.T) {
	ctx := context.Background()
	src := seedSmall(t)

	// Give one card a schedule, so that the export carries it.
	card := firstCardOf(t, src, "hello")
	cfgAnswer := card.Card
	cfgAnswer.State = 2
	cfgAnswer.Due = time.Now().AddDate(0, 0, 9)
	cfgAnswer.Memory.Stability = 12
	cfgAnswer.Memory.Difficulty = 4.5
	cfgAnswer.ScheduledDays = 9
	cfgAnswer.Reps = 3
	if _, err := src.AnswerCard(ctx, card.Card, cfgAnswer, 3, time.Second, time.Now()); err != nil {
		t.Fatalf("answer: %v", err)
	}

	path := filepath.Join(t.TempDir(), "backup.json")
	if err := src.ExportJSON(ctx, path); err != nil {
		t.Fatalf("export: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var probe backupFile
	if err := json.Unmarshal(raw, &probe); err != nil {
		t.Fatalf("backup is not JSON: %v", err)
	}
	if len(probe.Notes) != 2 || len(probe.Cards) != 2 {
		t.Fatalf("backup holds %d notes and %d cards", len(probe.Notes), len(probe.Cards))
	}

	dst := testDB(t)
	res, err := dst.Import(ctx, path, "")
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if res.Notes != 2 || res.Cards != 2 {
		t.Errorf("imported %+v", res)
	}
	totals, _ := dst.Totals(ctx)
	if totals.Notes != 2 || totals.Cards != 2 {
		t.Errorf("totals after import = %+v", totals)
	}
	restored := firstCardOf(t, dst, "hello")
	if restored.State != 2 || restored.ScheduledDays != 9 || restored.Memory.Stability != 12 {
		t.Errorf("schedule lost: %+v", restored.Card)
	}
}

func TestMarkdownRoundTrip(t *testing.T) {
	ctx := context.Background()
	src := seedSmall(t)
	dir := t.TempDir()
	if _, err := src.ExportMarkdown(ctx, dir); err != nil {
		t.Fatalf("export: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		t.Fatalf("no files exported (err %v)", err)
	}
	total := 0
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		if !strings.Contains(text, "# Deck: Lang") {
			t.Errorf("%s has no deck header:\n%s", e.Name(), text)
		}
		total += strings.Count(text, "\n## ")
	}
	if total != 2 {
		t.Errorf("markdown holds %d notes, want 2", total)
	}

	dst := testDB(t)
	for _, e := range entries {
		if _, err := dst.Import(ctx, filepath.Join(dir, e.Name()), ""); err != nil {
			t.Fatalf("import %s: %v", e.Name(), err)
		}
	}
	notes, err := dst.Notes(ctx, Query{})
	if err != nil {
		t.Fatalf("notes: %v", err)
	}
	if len(notes) != 2 {
		t.Fatalf("imported %d notes, want 2", len(notes))
	}
	found := false
	for _, n := range notes {
		if n.Model == render.Cloze && strings.Contains(n.Text, "{{c1::こんにちは}}") {
			found = true
			if len(n.Tags) != 1 || n.Tags[0] != "japanese" {
				t.Errorf("tags lost: %v", n.Tags)
			}
		}
	}
	if !found {
		t.Error("the cloze note did not survive the round trip")
	}
}

// TestAPKGImport builds the older Anki package layout and reads it back, which
// is the format most exported collections still have.
func TestAPKGImport(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	coll := filepath.Join(dir, "collection.anki2")

	conn, err := sqlite.Open(ctx, coll, sqlite.OpenOptions{})
	if err != nil {
		t.Fatalf("open collection: %v", err)
	}
	decks, _ := json.Marshal(map[string]any{
		"1": map[string]any{"id": 1, "name": "Default"},
		"2": map[string]any{"id": 2, "name": "Japanese\x1fVerbs"},
	})
	models, _ := json.Marshal(map[string]any{
		"10": map[string]any{"id": 10, "type": 0, "flds": []any{
			map[string]any{"name": "Front", "ord": 0},
			map[string]any{"name": "Back", "ord": 1},
		}},
		"11": map[string]any{"id": 11, "type": 1, "flds": []any{
			map[string]any{"name": "Text", "ord": 0},
		}},
	})
	created := time.Now().AddDate(0, 0, -30).Unix()
	for _, stmt := range []string{
		`CREATE TABLE col (id INTEGER PRIMARY KEY, crt INTEGER, decks TEXT, models TEXT)`,
		`CREATE TABLE notes (id INTEGER PRIMARY KEY, mid INTEGER, flds TEXT, tags TEXT)`,
		`CREATE TABLE cards (id INTEGER PRIMARY KEY, nid INTEGER, did INTEGER, ord INTEGER,
			type INTEGER, queue INTEGER, due INTEGER, ivl INTEGER, factor INTEGER, reps INTEGER, lapses INTEGER)`,
	} {
		if _, err := conn.Execute(ctx, stmt); err != nil {
			t.Fatalf("schema: %v", err)
		}
	}
	if _, err := conn.Execute(ctx, `INSERT INTO col(id, crt, decks, models) VALUES(1, ?, ?, ?)`,
		created, string(decks), string(models)); err != nil {
		t.Fatalf("col: %v", err)
	}
	if _, err := conn.Execute(ctx, `INSERT INTO notes(id, mid, flds, tags) VALUES(1, 10, ?, ?)`,
		"食べる\x1fto eat", " japanese "); err != nil {
		t.Fatalf("note 1: %v", err)
	}
	if _, err := conn.Execute(ctx, `INSERT INTO notes(id, mid, flds, tags) VALUES(2, 11, ?, ?)`,
		"{{c1::行く}} means to go", ""); err != nil {
		t.Fatalf("note 2: %v", err)
	}
	dueInFive := int64(30 + 5)
	if _, err := conn.Execute(ctx, `INSERT INTO cards(id, nid, did, ord, type, queue, due, ivl, factor, reps, lapses)
		VALUES(1, 1, 2, 0, 2, 2, ?, 21, 2500, 4, 1)`, dueInFive); err != nil {
		t.Fatalf("card 1: %v", err)
	}
	if _, err := conn.Execute(ctx, `INSERT INTO cards(id, nid, did, ord, type, queue, due, ivl, factor, reps, lapses)
		VALUES(2, 2, 1, 0, 0, 0, 0, 0, 2500, 0, 0)`); err != nil {
		t.Fatalf("card 2: %v", err)
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	media, _ := json.Marshal(map[string]string{"0": "cat.png"})
	apkg := filepath.Join(dir, "deck.apkg")
	f, err := os.Create(apkg)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, body := range map[string][]byte{
		"collection.anki2": readFile(t, coll),
		"media":            media,
		"0":                []byte("not really a png"),
	} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(body)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()

	mediaDir := filepath.Join(t.TempDir(), "media")
	dst := testDB(t)
	res, err := dst.Import(ctx, apkg, mediaDir)
	if err != nil {
		t.Fatalf("import apkg: %v", err)
	}
	if res.Notes != 2 {
		t.Errorf("imported %d notes, want 2", res.Notes)
	}
	if res.Decks < 2 {
		t.Errorf("imported %d decks, want the nested one too", res.Decks)
	}
	if _, err := os.Stat(filepath.Join(mediaDir, "cat.png")); err != nil {
		t.Errorf("media was not unpacked: %v", err)
	}

	notes, err := dst.Notes(ctx, Query{})
	if err != nil {
		t.Fatalf("notes: %v", err)
	}
	var basic, cloze *NoteRow
	for i := range notes {
		switch notes[i].Model {
		case render.Basic:
			basic = &notes[i]
		case render.Cloze:
			cloze = &notes[i]
		}
	}
	if basic == nil || basic.Front != "食べる" || basic.Back != "to eat" {
		t.Errorf("basic note = %+v", basic)
	}
	if basic != nil && len(basic.Tags) != 1 || basic != nil && basic.Tags[0] != "japanese" {
		t.Errorf("tags = %v", basic.Tags)
	}
	if cloze == nil || !strings.Contains(cloze.Text, "{{c1::行く}}") {
		t.Errorf("cloze note = %+v", cloze)
	}
	if basic != nil && basic.DeckPath == "" {
		t.Error("deck path missing")
	}
	// The nested deck name is split on the unit separator Anki uses.
	deckList, err := dst.Decks(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var nested bool
	for _, d := range deckList {
		if d.Path == "Japanese::Verbs" {
			nested = true
		}
	}
	if !nested {
		t.Errorf("nested deck not created: %v", deckPaths(deckList))
	}

	// The review card keeps a schedule in the future.
	card := firstCardOf(t, dst, "食べる")
	if card.State != 2 {
		t.Errorf("imported card state = %v, want review", card.State)
	}
	if card.Due.Before(time.Now()) {
		t.Errorf("imported card is already due: %v", card.Due)
	}
	if card.ScheduledDays < 4 || card.ScheduledDays > 6 {
		t.Errorf("imported interval = %d days, want about 5", card.ScheduledDays)
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func deckPaths(decks []*Deck) []string {
	out := make([]string, len(decks))
	for i, d := range decks {
		out[i] = d.Path
	}
	return out
}

func firstCardOf(t *testing.T, db *DB, title string) Card {
	t.Helper()
	notes, err := db.Notes(context.Background(), Query{Text: title})
	if err != nil || len(notes) == 0 {
		t.Fatalf("no note matching %q (err %v)", title, err)
	}
	cards, err := db.CardsOfNote(context.Background(), notes[0].ID)
	if err != nil || len(cards) == 0 {
		t.Fatalf("no cards for %q", title)
	}
	return cards[0]
}
