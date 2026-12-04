package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
	"openanki/internal/fsrs"

	"openanki/internal/render"
	"openanki/internal/sched"
)

// Note is the content of one idea, and the deck it lives in.
type Note struct {
	ID       string
	Deck     string // deck id
	DeckPath string
	Model    render.Model
	Front    string
	Back     string
	Text     string
	Extra    string
	Tags     []string
	Created  time.Time
	Updated  time.Time
}

// Title is the first line of the note, for lists.
func (n Note) Title() string {
	src := n.Front
	if n.Model == render.Cloze {
		src = n.Text
	}
	return render.Plain(src)
}

// Card is one schedulable unit of a note.
type Card struct {
	sched.Card
	Note        string
	Deck        string
	Ordinal     int
	Created     time.Time
	NoteTitle   string
	DeckPath    string
	Model       render.Model
	Tags        []string
	Front, Back string
	Text, Extra string
}

// NoteRow is a note with a summary of the cards it makes, for the browser.
type NoteRow struct {
	Note
	Cards    int
	Due      int
	New      int
	Learning int
}

// ---------------------------------------------------------------------------
// Writing

// SaveNote inserts or updates a note and keeps its cards in step: a cloze note
// makes one card per cloze, a basic note exactly one, and cards whose cloze is
// gone disappear.
func (db *DB) SaveNote(ctx context.Context, n *Note) error {
	now := time.Now()
	if n.ID == "" {
		n.ID = newID()
		n.Created = now
	}
	n.Updated = now
	if n.Model == "" {
		n.Model = render.Basic
	}
	tagJSON, tagText := TagList(n.Tags)
	full := searchText(n.Front, n.Back, n.Text, n.Extra, strings.Join(n.Tags, " "))

	ordinals := []int{0}
	if n.Model == render.Cloze {
		ordinals = render.ClozeOrdinals(n.Text)
	}

	existing, err := db.cardsOfNote(ctx, n.ID)
	if err != nil {
		return err
	}
	have := map[int]Card{}
	for _, c := range existing {
		have[c.Ordinal] = c
	}

	var stmts []sqliteStatement
	stmts = append(stmts, sqliteStatement{
		SQL: `INSERT INTO notes(id, deck, model, front, back, text, extra, tags, tagtext, search, created, updated)
		      VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		      ON CONFLICT(id) DO UPDATE SET
		        deck = excluded.deck, model = excluded.model, front = excluded.front,
		        back = excluded.back, text = excluded.text, extra = excluded.extra,
		        tags = excluded.tags, tagtext = excluded.tagtext, search = excluded.search,
		        updated = excluded.updated`,
		Args: []any{n.ID, n.Deck, string(n.Model), n.Front, n.Back, n.Text, n.Extra,
			tagJSON, tagText, full, unix(n.Created), unix(n.Updated)},
	})

	wanted := map[int]bool{}
	for _, ord := range ordinals {
		wanted[ord] = true
		if _, ok := have[ord]; ok {
			stmts = append(stmts, sqliteStatement{
				SQL:  `UPDATE cards SET deck = ? WHERE note = ? AND ordinal = ?`,
				Args: []any{n.Deck, n.ID, ord},
			})
			continue
		}
		stmts = append(stmts, sqliteStatement{
			SQL: `INSERT INTO cards(id, note, deck, ordinal, state, due, stability, difficulty,
			      reps, lapses, step, scheduled, last_review, created)
			      VALUES(?, ?, ?, ?, 0, 0, 0, 0, 0, 0, 0, 0, 0, ?)`,
			Args: []any{newID(), n.ID, n.Deck, ord, unix(now)},
		})
	}
	for ord, c := range have {
		if !wanted[ord] {
			stmts = append(stmts,
				sqliteStatement{SQL: `DELETE FROM reviews WHERE card = ?`, Args: []any{c.ID}},
				sqliteStatement{SQL: `DELETE FROM cards WHERE id = ?`, Args: []any{c.ID}},
			)
		}
	}
	return db.runStatements(ctx, stmts)
}

// DeleteNote removes a note, its cards, and their review history.
func (db *DB) DeleteNote(ctx context.Context, id string) error {
	cards, err := db.cardsOfNote(ctx, id)
	if err != nil {
		return err
	}
	stmts := []sqliteStatement{{SQL: `DELETE FROM notes WHERE id = ?`, Args: []any{id}}}
	for _, c := range cards {
		stmts = append(stmts,
			sqliteStatement{SQL: `DELETE FROM reviews WHERE card = ?`, Args: []any{c.ID}},
			sqliteStatement{SQL: `DELETE FROM cards WHERE id = ?`, Args: []any{c.ID}},
		)
	}
	return db.runStatements(ctx, stmts)
}

// SetTags rewrites a note's tags.
func (db *DB) SetTags(ctx context.Context, id string, tags []string) error {
	tagJSON, tagText := TagList(tags)
	_, err := db.exec(ctx, `UPDATE notes SET tags = ?, tagtext = ?, updated = ? WHERE id = ?`,
		tagJSON, tagText, unix(time.Now()), id)
	return err
}

// ---------------------------------------------------------------------------
// Reading

const noteColumns = `n.id, n.deck, d.path, n.model, n.front, n.back, n.text, n.extra, n.tags, n.created, n.updated`

func scanNote(r []any) Note {
	return Note{
		ID:       toStr(r[0]),
		Deck:     toStr(r[1]),
		DeckPath: toStr(r[2]),
		Model:    render.Model(toStr(r[3])),
		Front:    toStr(r[4]),
		Back:     toStr(r[5]),
		Text:     toStr(r[6]),
		Extra:    toStr(r[7]),
		Tags:     ParseTags(toStr(r[8])),
		Created:  fromUnix(toInt(r[9])),
		Updated:  fromUnix(toInt(r[10])),
	}
}

// NoteByID reads one note.
func (db *DB) NoteByID(ctx context.Context, id string) (Note, error) {
	rows, err := db.query(ctx, `SELECT `+noteColumns+` FROM notes n JOIN decks d ON d.id = n.deck WHERE n.id = ?`, id)
	if err != nil {
		return Note{}, err
	}
	if len(rows.Values) == 0 {
		return Note{}, fmt.Errorf("store: no note %s", id)
	}
	return scanNote(rows.Values[0]), nil
}

// Query is a search over the collection.
type Query struct {
	// DeckPath limits the search to a deck and its children.
	DeckPath string
	// Tags must all be present.
	Tags []string
	// NotTags must all be absent.
	NotTags []string
	// Text matches titles and bodies.
	Text string
	// State is "", "new", "due", "learning" or "review".
	State string
	// Limit and Offset page the results.
	Limit, Offset int
	// Sort is "updated", "created", "title" or "due".
	Sort string
}

// ParseQuery reads the search syntax the browser offers:
// `deck:path tag:name -tag:name is:new|due|review|learning`, then free text.
func ParseQuery(s string) Query {
	var q Query
	var words []string
	for _, field := range strings.Fields(s) {
		lower := strings.ToLower(field)
		switch {
		case strings.HasPrefix(lower, "tag:"):
			q.Tags = append(q.Tags, field[4:])
		case strings.HasPrefix(lower, "-tag:"):
			q.NotTags = append(q.NotTags, field[5:])
		case strings.HasPrefix(lower, "deck:"):
			q.DeckPath = strings.TrimSuffix(field[5:], "*")
		case strings.HasPrefix(lower, "is:"):
			q.State = lower[3:]
		case strings.HasPrefix(field, "-"):
			q.NotTags = append(q.NotTags, field[1:])
		default:
			words = append(words, field)
		}
	}
	q.Text = strings.ToLower(strings.Join(words, " "))
	return q
}

// Notes returns the notes matching a query, with their card summaries.
func (db *DB) Notes(ctx context.Context, q Query) ([]NoteRow, error) {
	var where []string
	var args []any
	if q.DeckPath != "" {
		where = append(where, `(d.path = ? OR d.path LIKE ? ESCAPE '\')`)
		args = append(args, q.DeckPath, likePrefix(q.DeckPath)+"%")
	}
	for _, t := range q.Tags {
		where = append(where, `n.tagtext LIKE ? ESCAPE '\'`)
		args = append(args, "% "+likeEscape(t)+" %")
	}
	for _, t := range q.NotTags {
		where = append(where, `n.tagtext NOT LIKE ? ESCAPE '\'`)
		args = append(args, "% "+likeEscape(t)+" %")
	}
	for _, w := range strings.Fields(q.Text) {
		where = append(where, `n.search LIKE ? ESCAPE '\'`)
		args = append(args, "%"+likeEscape(w)+"%")
	}
	switch q.State {
	case "new":
		where = append(where, `EXISTS (SELECT 1 FROM cards c WHERE c.note = n.id AND c.state = 0)`)
	case "due":
		where = append(where, fmt.Sprintf(`EXISTS (SELECT 1 FROM cards c WHERE c.note = n.id AND c.state <> 0 AND c.due <= %d)`, time.Now().Unix()))
	case "learning":
		where = append(where, `EXISTS (SELECT 1 FROM cards c WHERE c.note = n.id AND c.state IN (1, 3))`)
	case "review":
		where = append(where, `EXISTS (SELECT 1 FROM cards c WHERE c.note = n.id AND c.state = 2)`)
	}
	clause := ""
	if len(where) > 0 {
		clause = " WHERE " + strings.Join(where, " AND ")
	}
	order := "d.path ASC, n.created ASC"
	switch q.Sort {
	case "created":
		order = "n.created DESC"
	case "title":
		order = "n.front ASC"
	case "due":
		order = `(SELECT MIN(c.due) FROM cards c WHERE c.note = n.id) ASC`
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 200
	}
	rows, err := db.query(ctx, `SELECT `+noteColumns+` FROM notes n JOIN decks d ON d.id = n.deck`+clause+
		` ORDER BY `+order+` LIMIT ? OFFSET ?`,
		append(args, limit, q.Offset)...)
	if err != nil {
		return nil, err
	}
	// One pass over the cards fills every row's summary, instead of a query
	// per note.
	summaries, err := db.cardSummaries(ctx, time.Now())
	if err != nil {
		return nil, err
	}
	out := make([]NoteRow, 0, len(rows.Values))
	for _, r := range rows.Values {
		row := NoteRow{Note: scanNote(r)}
		if s, ok := summaries[row.ID]; ok {
			row.Cards, row.New, row.Due, row.Learning = s.Cards, s.New, s.Due, s.Learning
		}
		out = append(out, row)
	}
	return out, nil
}

func (db *DB) cardSummaries(ctx context.Context, now time.Time) (map[string]NoteRow, error) {
	rows, err := db.query(ctx, `SELECT note,
		COUNT(*),
		SUM(CASE WHEN state = 0 THEN 1 ELSE 0 END),
		SUM(CASE WHEN state = 2 AND due <= ? THEN 1 ELSE 0 END),
		SUM(CASE WHEN state IN (1, 3) THEN 1 ELSE 0 END)
		FROM cards GROUP BY note`, now.Unix())
	if err != nil {
		return nil, err
	}
	out := make(map[string]NoteRow, len(rows.Values))
	for _, r := range rows.Values {
		out[toStr(r[0])] = NoteRow{
			Cards:    int(toInt(r[1])),
			New:      int(toInt(r[2])),
			Due:      int(toInt(r[3])),
			Learning: int(toInt(r[4])),
		}
	}
	return out, nil
}

// AllTags lists every tag in use with how many notes carry it.
func (db *DB) AllTags(ctx context.Context) (map[string]int, error) {
	rows, err := db.query(ctx, `SELECT tags FROM notes`)
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, r := range rows.Values {
		for _, t := range ParseTags(toStr(r[0])) {
			out[t]++
		}
	}
	return out, nil
}

func (db *DB) cardsOfNote(ctx context.Context, noteID string) ([]Card, error) {
	rows, err := db.query(ctx, cardColumns+` WHERE c.note = ? ORDER BY c.ordinal`, noteID)
	if err != nil {
		return nil, err
	}
	return scanCards(rows), nil
}

// CardsOfNote returns a note's cards, in ordinal order.
func (db *DB) CardsOfNote(ctx context.Context, noteID string) ([]Card, error) {
	return db.cardsOfNote(ctx, noteID)
}

const cardColumns = `SELECT c.id, c.note, c.deck, c.ordinal, c.state, c.due, c.stability, c.difficulty,
	c.reps, c.lapses, c.step, c.scheduled, c.last_review, c.created,
	n.front, n.back, n.text, n.extra, n.model, n.tags, d.path
	FROM cards c JOIN notes n ON n.id = c.note JOIN decks d ON d.id = c.deck`

func scanCards(rows sqlite.Rows) []Card {
	out := make([]Card, 0, len(rows.Values))
	for _, r := range rows.Values {
		c := Card{
			Card: sched.Card{
				ID:            toStr(r[0]),
				State:         sched.State(toInt(r[4])),
				Due:           fromUnix(toInt(r[5])),
				Memory:        fsrs.Memory{Stability: toFloat(r[6]), Difficulty: toFloat(r[7])},
				Reps:          int(toInt(r[8])),
				Lapses:        int(toInt(r[9])),
				Step:          int(toInt(r[10])),
				ScheduledDays: int(toInt(r[11])),
				LastReview:    fromUnix(toInt(r[12])),
			},
			Note:     toStr(r[1]),
			Deck:     toStr(r[2]),
			Ordinal:  int(toInt(r[3])),
			Created:  fromUnix(toInt(r[13])),
			Front:    toStr(r[14]),
			Back:     toStr(r[15]),
			Text:     toStr(r[16]),
			Extra:    toStr(r[17]),
			Model:    render.Model(toStr(r[18])),
			Tags:     ParseTags(toStr(r[19])),
			DeckPath: toStr(r[20]),
		}
		c.NoteTitle = c.title()
		out = append(out, c)
	}
	return out
}

func (c Card) title() string {
	src := c.Front
	if c.Model == render.Cloze {
		src = c.Text
	}
	return render.Plain(src)
}

func likeEscape(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}
