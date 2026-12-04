package store

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openanki/internal/render"
)

func TestSeedLibraryImportsTheShippedDecks(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := Open(ctx, filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	media := filepath.Join(dir, "media")
	if err := db.SeedLibrary(ctx, media); err != nil {
		t.Fatalf("seed library: %v", err)
	}

	decks, err := db.Decks(ctx)
	if err != nil {
		t.Fatalf("decks: %v", err)
	}
	if len(decks) < 8 {
		t.Fatalf("only %d decks were imported", len(decks))
	}

	rows, err := db.Notes(ctx, Query{Limit: 2000})
	if err != nil {
		t.Fatalf("notes: %v", err)
	}
	if len(rows) < 80 {
		t.Errorf("the library holds %d notes, expected the shipped decks", len(rows))
	}

	// Every sound a card plays must exist, or the button fails on first use.
	missing := map[string]bool{}
	for _, n := range rows {
		for _, src := range []string{n.Front, n.Back, n.Text, n.Extra} {
			for _, name := range soundNames(src) {
				if _, err := os.Stat(filepath.Join(media, name)); err != nil {
					missing[name] = true
				}
			}
		}
	}
	if len(missing) > 0 {
		names := make([]string, 0, len(missing))
		for name := range missing {
			names = append(names, name)
		}
		t.Errorf("cards play sounds that were not written: %s", strings.Join(names, ", "))
	}

	// A second start adds nothing.
	before := len(rows)
	if err := db.SeedLibrary(ctx, media); err != nil {
		t.Fatalf("seed library again: %v", err)
	}
	after, err := db.Notes(ctx, Query{Limit: 2000})
	if err != nil {
		t.Fatalf("notes: %v", err)
	}
	if len(after) != before {
		t.Errorf("importing twice added %d notes", len(after)-before)
	}
}

func TestSeedLibraryLeavesAnExistingDeckAlone(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := Open(ctx, filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	deck, err := db.ensureDeck(ctx, "唱歌技巧::呼吸")
	if err != nil {
		t.Fatalf("deck: %v", err)
	}
	note := &Note{Deck: deck.ID, Front: "我自己的卡片", Back: "不要被覆盖"}
	if err := db.SaveNote(ctx, note); err != nil {
		t.Fatalf("save: %v", err)
	}

	if err := db.SeedLibrary(ctx, filepath.Join(dir, "media")); err != nil {
		t.Fatalf("seed library: %v", err)
	}
	rows, err := db.Notes(ctx, Query{Limit: 2000})
	if err != nil {
		t.Fatalf("notes: %v", err)
	}
	for _, n := range rows {
		if n.Front == "我自己的卡片" {
			return // kept, and nothing else of that deck was added
		}
	}
	t.Error("the user's own card was replaced")
}

// TestSeedLibraryUpgradesAnExistingCollection guards the release upgrade case:
// a user who already has the root decks from an older version must still get
// the files added later, without their own cards being replaced.
func TestSeedLibraryUpgradesAnExistingCollection(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := Open(ctx, filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	for _, path := range []string{"日语入门", "唱歌技巧", "学习资源"} {
		deck, err := db.ensureDeck(ctx, path)
		if err != nil {
			t.Fatalf("deck %s: %v", path, err)
		}
		note := &Note{Deck: deck.ID, Front: "旧版自转卡片 " + path, Back: "保留"}
		if err := db.SaveNote(ctx, note); err != nil {
			t.Fatalf("save: %v", err)
		}
	}
	// The old seed marker used to make SeedLibrary skip every file.
	if err := db.SetSetting(ctx, "library", "1"); err != nil {
		t.Fatalf("old marker: %v", err)
	}

	if err := db.SeedLibrary(ctx, filepath.Join(dir, "media")); err != nil {
		t.Fatalf("seed library: %v", err)
	}

	rows, err := db.Notes(ctx, Query{Limit: 5000})
	if err != nil {
		t.Fatalf("notes: %v", err)
	}
	custom := 0
	for _, n := range rows {
		if strings.HasPrefix(n.Front, "旧版自转卡片 ") {
			custom++
		}
	}
	if custom != 3 {
		t.Errorf("kept %d of the 3 existing cards, want all of them", custom)
	}
	for _, path := range []string{"日语入门::词汇", "日语入门::音调", "学习资源::日语", "唱歌技巧::呼吸"} {
		sub, err := db.Notes(ctx, Query{DeckPath: path, Limit: 5000})
		if err != nil {
			t.Fatalf("notes of %s: %v", path, err)
		}
		if len(sub) == 0 {
			t.Errorf("%s was not added to the existing collection", path)
		}
	}

	before := len(rows)
	if err := db.SeedLibrary(ctx, filepath.Join(dir, "media")); err != nil {
		t.Fatalf("seed library again: %v", err)
	}
	after, err := db.Notes(ctx, Query{Limit: 5000})
	if err != nil {
		t.Fatalf("notes: %v", err)
	}
	if len(after) != before {
		t.Errorf("re-seeding an upgraded collection added %d notes", len(after)-before)
	}
}

// TestRestoreLibraryBringsBackMissingCards checks the settings-screen button:
// clearing the file versions must re-import a card the user deleted.
func TestRestoreLibraryBringsBackMissingCards(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := Open(ctx, filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	media := filepath.Join(dir, "media")

	if err := db.SeedLibrary(ctx, media); err != nil {
		t.Fatalf("seed library: %v", err)
	}
	rows, err := db.Notes(ctx, Query{DeckPath: "日语入门::假名", Limit: 5000})
	if err != nil {
		t.Fatalf("notes: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("the kana deck is empty")
	}
	target := rows[0]
	if _, err := db.exec(ctx, `DELETE FROM cards WHERE note = ?`, target.ID); err != nil {
		t.Fatalf("delete cards: %v", err)
	}
	if _, err := db.exec(ctx, `DELETE FROM notes WHERE id = ?`, target.ID); err != nil {
		t.Fatalf("delete note: %v", err)
	}

	if err := db.RestoreLibrary(ctx, media); err != nil {
		t.Fatalf("restore library: %v", err)
	}
	restored, err := db.Notes(ctx, Query{DeckPath: "日语入门::假名", Limit: 5000})
	if err != nil {
		t.Fatalf("notes after restore: %v", err)
	}
	for _, n := range restored {
		if n.Front == target.Front && n.Back == target.Back {
			return
		}
	}
	t.Errorf("the deleted card %q was not restored", target.Front)
}

// soundNames reads the [sound:file] and {{audio:file}} tokens of a note.
func soundNames(src string) []string {
	var out []string
	for _, pair := range [][2]string{{"[sound:", "]"}, {"{{audio:", "}}"}} {
		rest := src
		for {
			start := strings.Index(rest, pair[0])
			if start < 0 {
				break
			}
			rest = rest[start+len(pair[0]):]
			end := strings.Index(rest, pair[1])
			if end < 0 {
				break
			}
			if name := strings.TrimSpace(rest[:end]); name != "" {
				out = append(out, name)
			}
			rest = rest[end+len(pair[1]):]
		}
	}
	return out
}

// TestSeedLibraryImportsEveryFileOfARoot guards the case that made only the
// first file of a set import: several shipped files share one root deck, and
// a deck created earlier in the same run must not look like the user's own.
func TestSeedLibraryImportsEveryFileOfARoot(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := Open(ctx, filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	if err := db.SeedLibrary(ctx, filepath.Join(dir, "media")); err != nil {
		t.Fatalf("seed library: %v", err)
	}

	// Each shipped file must have contributed notes under its own root.
	for _, path := range []string{"日语入门::假名", "日语入门::音调", "日语入门::词汇", "日语入门::语法", "日语入门::汉字", "日语入门::会话"} {
		rows, err := db.Notes(ctx, Query{DeckPath: path, Limit: 5000})
		if err != nil {
			t.Fatalf("notes of %s: %v", path, err)
		}
		if len(rows) == 0 {
			t.Errorf("%s is empty: a shipped file did not import", path)
		}
	}
}

// TestSeedLibraryCardsRenderJapanese guards the notations the shipped decks
// rely on: a card that uses furigana or a pitch accent must really produce
// ruby or a contour, not show the brackets.
func TestSeedLibraryCardsRenderJapanese(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := Open(ctx, filepath.Join(dir, "library.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	if err := db.SeedLibrary(ctx, filepath.Join(dir, "media")); err != nil {
		t.Fatalf("seed library: %v", err)
	}

	rows, err := db.Notes(ctx, Query{DeckPath: "日语入门::词汇", Limit: 5000})
	if err != nil {
		t.Fatalf("notes: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("the vocabulary deck is empty")
	}
	r := render.New()
	sawRuby, sawPitch := false, false
	for _, n := range rows {
		html := r.Card(render.Note{Model: render.Basic, Front: n.Front, Back: n.Back}, render.Answer)
		if strings.Contains(html, "<ruby") {
			sawRuby = true
		}
		if strings.Contains(html, `class="pitch"`) {
			sawPitch = true
		}
		// A notation that was left unparsed shows its brackets to the learner.
		if strings.Contains(n.Front, "[") && strings.Contains(html, "是什么意思？") {
			for _, bad := range []string{"|0]", "|1]", "|2]", "|3]", "|4]"} {
				if strings.Contains(html, bad) {
					t.Errorf("a pitch notation was left unparsed in %q", n.Front)
				}
			}
		}
	}
	if !sawRuby {
		t.Error("no vocabulary card rendered furigana")
	}
	if !sawPitch {
		t.Error("no vocabulary card rendered a pitch contour")
	}
}
