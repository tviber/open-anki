package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"openanki/internal/render"
)

// ImportResult reports what an import added.
type ImportResult struct {
	Decks int
	Notes int
	Cards int
}

// ---------------------------------------------------------------------------
// JSON

type backupFile struct {
	App      string       `json:"app"`
	Version  int          `json:"version"`
	Exported string       `json:"exported"`
	Decks    []backupDeck `json:"decks"`
	Notes    []backupNote `json:"notes"`
	Cards    []backupCard `json:"cards"`
}

type backupDeck struct {
	Path string `json:"path"`
}

type backupNote struct {
	Deck  string   `json:"deck"`
	Model string   `json:"model"`
	Front string   `json:"front,omitempty"`
	Back  string   `json:"back,omitempty"`
	Text  string   `json:"text,omitempty"`
	Extra string   `json:"extra,omitempty"`
	Tags  []string `json:"tags,omitempty"`
}

type backupCard struct {
	Note       int     `json:"note"`
	Ordinal    int     `json:"ordinal"`
	State      int     `json:"state"`
	Due        int64   `json:"due"`
	Stability  float64 `json:"stability"`
	Difficulty float64 `json:"difficulty"`
	Reps       int     `json:"reps"`
	Lapses     int     `json:"lapses"`
	Scheduled  int     `json:"scheduled"`
	LastReview int64   `json:"lastReview"`
}

// ExportJSON writes the whole collection, scheduling state included, to path.
func (db *DB) ExportJSON(ctx context.Context, path string) error {
	decks, err := db.Decks(ctx)
	if err != nil {
		return err
	}
	byID := map[string]*Deck{}
	file := backupFile{App: "cadence", Version: 1, Exported: time.Now().Format(time.RFC3339)}
	for _, d := range decks {
		byID[d.ID] = d
		file.Decks = append(file.Decks, backupDeck{Path: d.Path})
	}

	rows, err := db.query(ctx, `SELECT id, deck, model, front, back, text, extra, tags FROM notes ORDER BY created`)
	if err != nil {
		return err
	}
	noteIndex := map[string]int{}
	for _, r := range rows.Values {
		id := toStr(r[0])
		deckPath := ""
		if d, ok := byID[toStr(r[1])]; ok {
			deckPath = d.Path
		}
		noteIndex[id] = len(file.Notes)
		file.Notes = append(file.Notes, backupNote{
			Deck:  deckPath,
			Model: toStr(r[2]),
			Front: toStr(r[3]),
			Back:  toStr(r[4]),
			Text:  toStr(r[5]),
			Extra: toStr(r[6]),
			Tags:  ParseTags(toStr(r[7])),
		})
	}

	cards, err := db.query(ctx, `SELECT note, ordinal, state, due, stability, difficulty, reps, lapses, scheduled, last_review FROM cards`)
	if err != nil {
		return err
	}
	for _, r := range cards.Values {
		idx, ok := noteIndex[toStr(r[0])]
		if !ok {
			continue
		}
		file.Cards = append(file.Cards, backupCard{
			Note: idx, Ordinal: int(toInt(r[1])), State: int(toInt(r[2])),
			Due: toInt(r[3]), Stability: toFloat(r[4]), Difficulty: toFloat(r[5]),
			Reps: int(toInt(r[6])), Lapses: int(toInt(r[7])), Scheduled: int(toInt(r[8])),
			LastReview: toInt(r[9]),
		})
	}

	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (db *DB) importJSON(ctx context.Context, path string) (ImportResult, error) {
	var res ImportResult
	raw, err := os.ReadFile(path)
	if err != nil {
		return res, err
	}
	var file backupFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return res, fmt.Errorf("不是有效的 JSON 备份：%w", err)
	}
	return db.importBackup(ctx, file)
}

// importBackup writes a parsed backup into the collection.
func (db *DB) importBackup(ctx context.Context, file backupFile) (ImportResult, error) {
	var res ImportResult
	if len(file.Notes) == 0 {
		return res, fmt.Errorf("备份里没有笔记")
	}

	deckByName := map[string]*Deck{}
	for _, d := range file.Decks {
		deck, err := db.ensureDeck(ctx, d.Path)
		if err != nil {
			return res, err
		}
		deckByName[d.Path] = deck
		res.Decks++
	}

	noteIDs := make([]string, len(file.Notes))
	for i, n := range file.Notes {
		deck := deckByName[n.Deck]
		if deck == nil {
			created, err := db.ensureDeck(ctx, n.Deck)
			if err != nil {
				return res, err
			}
			deck = created
			deckByName[n.Deck] = deck
		}
		note := &Note{
			Deck:  deck.ID,
			Model: render.Model(n.Model),
			Front: n.Front, Back: n.Back, Text: n.Text, Extra: n.Extra, Tags: n.Tags,
		}
		if err := db.SaveNote(ctx, note); err != nil {
			return res, err
		}
		noteIDs[i] = note.ID
		res.Notes++
	}

	for _, c := range file.Cards {
		if c.Note < 0 || c.Note >= len(noteIDs) {
			continue
		}
		cards, err := db.cardsOfNote(ctx, noteIDs[c.Note])
		if err != nil {
			continue
		}
		for _, card := range cards {
			if card.Ordinal != c.Ordinal {
				continue
			}
			if err := db.RestoreSchedule(ctx, card.ID, c.State, c.Due, c.Stability, c.Difficulty,
				c.Reps, c.Lapses, c.Scheduled, c.LastReview); err != nil {
				return res, err
			}
			res.Cards++
		}
	}
	return res, nil
}

// RestoreSchedule writes a card's scheduling as an import found it.
func (db *DB) RestoreSchedule(ctx context.Context, id string, state int, due int64, stability, difficulty float64, reps, lapses, scheduled int, lastReview int64) error {
	_, err := db.exec(ctx, `UPDATE cards SET state = ?, due = ?, stability = ?, difficulty = ?,
		reps = ?, lapses = ?, scheduled = ?, last_review = ? WHERE id = ?`,
		state, due, stability, difficulty, reps, lapses, scheduled, lastReview, id)
	return err
}

// ---------------------------------------------------------------------------
// Markdown

// ExportMarkdown writes one Markdown file per root deck into dir.
func (db *DB) ExportMarkdown(ctx context.Context, dir string) (int, error) {
	decks, err := db.Decks(ctx)
	if err != nil {
		return 0, err
	}
	byID := map[string]*Deck{}
	for _, d := range decks {
		byID[d.ID] = d
	}
	count := 0
	for _, root := range decks {
		if root.Parent != "" {
			continue
		}
		var b strings.Builder
		sub, err := db.decksUnder(ctx, root.Path)
		if err != nil {
			return count, err
		}
		for _, d := range sub {
			rows, err := db.notesOfDeck(ctx, d.ID)
			if err != nil {
				return count, err
			}
			if len(rows) == 0 {
				continue
			}
			fmt.Fprintf(&b, "# Deck: %s\n\n", d.Path)
			for i, n := range rows {
				title := n.Title()
				if title == "" {
					title = fmt.Sprintf("卡片 %d", i+1)
				}
				fmt.Fprintf(&b, "## %d. %s\n\n", i+1, title)
				kind := "basic"
				if n.Model == render.Cloze {
					kind = "cloze"
				}
				meta := "<!-- cadence: " + kind
				if len(n.Tags) > 0 {
					meta += " | tags: " + strings.Join(n.Tags, ", ")
				}
				meta += " -->\n\n"
				b.WriteString(meta)
				if n.Model == render.Cloze {
					b.WriteString(strings.TrimSpace(n.Text))
					if strings.TrimSpace(n.Extra) != "" {
						b.WriteString("\n\n" + strings.TrimSpace(n.Extra))
					}
				} else {
					b.WriteString(strings.TrimSpace(n.Front))
					b.WriteString("\n\n***\n\n")
					b.WriteString(strings.TrimSpace(n.Back))
				}
				b.WriteString("\n\n")
			}
		}
		if b.Len() == 0 {
			continue
		}
		name := strings.ReplaceAll(root.Path, "::", " - ")
		name = sanitizeFile(name)
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(b.String()), 0o644); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func (db *DB) notesOfDeck(ctx context.Context, deckID string) ([]Note, error) {
	rows, err := db.query(ctx, `SELECT `+noteColumns+` FROM notes n JOIN decks d ON d.id = n.deck
		WHERE n.deck = ? ORDER BY n.created`, deckID)
	if err != nil {
		return nil, err
	}
	out := make([]Note, 0, len(rows.Values))
	for _, r := range rows.Values {
		out = append(out, scanNote(r))
	}
	return out, nil
}

func sanitizeFile(name string) string {
	r := strings.NewReplacer("/", "-", "\\", "-", ":", "-", "*", "", "?", "", "\"", "", "<", "", ">", "", "|", "")
	return strings.TrimSpace(r.Replace(name))
}

func (db *DB) importMarkdown(ctx context.Context, path string) (ImportResult, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ImportResult{}, err
	}
	name := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), ".md"), ".markdown")
	return db.importMarkdownText(ctx, string(raw), name)
}

// markdownNote is a parsed note plus the deck path its file assigned to it.
// Parsing is separate from saving so the library importer can check which
// notes are already present before writing anything.
type markdownNote struct {
	DeckPath string
	Note
}

// parseMarkdownNotes reads a Markdown deck. fallbackDeck names the deck of a
// file that starts with a note instead of a "# Deck:" line.
func parseMarkdownNotes(text, fallbackDeck string) []markdownNote {
	text = strings.ReplaceAll(text, "\r\n", "\n")

	lines := strings.Split(text, "\n")
	deckPath := fallbackDeck
	model := render.Basic
	var tags []string
	var body []string
	var out []markdownNote

	flush := func() {
		content := strings.TrimSpace(strings.Join(body, "\n"))
		body = nil
		if content == "" {
			return
		}
		note := Note{Model: model, Tags: tags}
		if model == render.Cloze {
			note.Text = content
		} else {
			parts := strings.Split(content, "\n***\n")
			note.Front = strings.TrimSpace(parts[0])
			if len(parts) > 1 {
				note.Back = strings.TrimSpace(strings.Join(parts[1:], "\n***\n"))
			}
		}
		if strings.TrimSpace(note.Front+note.Text) == "" {
			return
		}
		out = append(out, markdownNote{DeckPath: deckPath, Note: note})
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "# Deck:"):
			flush()
			deckPath = strings.TrimSpace(strings.TrimPrefix(trimmed, "# Deck:"))
			model = render.Basic
			tags = nil
		case strings.HasPrefix(trimmed, "## "):
			flush()
			model = render.Basic
			tags = nil
		case strings.HasPrefix(trimmed, "<!-- cadence:"):
			meta := strings.TrimSuffix(strings.TrimPrefix(trimmed, "<!-- cadence:"), "-->")
			model, tags = parseNoteMeta(meta)
		default:
			body = append(body, line)
		}
	}
	flush()
	return out
}

// importMarkdownText reads a Markdown deck and saves every note it contains.
func (db *DB) importMarkdownText(ctx context.Context, text, fallbackDeck string) (ImportResult, error) {
	parsed := parseMarkdownNotes(text, fallbackDeck)
	for i := range parsed {
		deck, err := db.ensureDeck(ctx, parsed[i].DeckPath)
		if err != nil {
			return ImportResult{}, err
		}
		parsed[i].Deck = deck.ID
		if err := db.SaveNote(ctx, &parsed[i].Note); err != nil {
			return ImportResult{}, err
		}
	}
	return ImportResult{Notes: len(parsed), Cards: len(parsed)}, nil
}

func parseNoteMeta(meta string) (render.Model, []string) {
	model := render.Basic
	var tags []string
	for _, part := range strings.Split(meta, "|") {
		part = strings.TrimSpace(part)
		switch {
		case strings.HasPrefix(part, "tags:"):
			for _, t := range strings.Split(strings.TrimPrefix(part, "tags:"), ",") {
				if t = strings.TrimSpace(t); t != "" {
					tags = append(tags, t)
				}
			}
		case strings.Contains(part, "cloze"):
			model = render.Cloze
		}
	}
	return model, tags
}

// ---------------------------------------------------------------------------
// Dispatch

// Import reads a JSON backup, a Markdown deck or an Anki package.
func (db *DB) Import(ctx context.Context, path, mediaDir string) (ImportResult, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return db.importJSON(ctx, path)
	case ".md", ".markdown":
		return db.importMarkdown(ctx, path)
	case ".apkg", ".colpkg":
		return db.importAPKG(ctx, path, mediaDir)
	}
	return ImportResult{}, fmt.Errorf("不支持的文件类型：%s", filepath.Ext(path))
}
