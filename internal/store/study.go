package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"openanki/internal/fsrs"
	"openanki/internal/sched"
)

// BuildQueue gathers the cards of a deck subtree that are ready now, in the
// order a session shows them: learning first because it is about to be
// forgotten, then the reviews that are most overdue, then new cards.
func (db *DB) BuildQueue(ctx context.Context, deckPath string, now time.Time, newLimit int) ([]Card, error) {
	scope, scopeArgs := deckScope(deckPath)

	args := append(append([]any{}, scopeArgs...), now.Unix(), 60)
	learning, err := db.query(ctx, cardColumns+` WHERE 1=1`+scope+
		` AND c.state IN (1, 3) AND c.due <= ? ORDER BY c.due ASC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}

	args = append(append([]any{}, scopeArgs...), now.Unix(), 300)
	review, err := db.query(ctx, cardColumns+` WHERE 1=1`+scope+
		` AND c.state = 2 AND c.due <= ? ORDER BY c.due ASC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}

	out := append(scanCards(learning), scanCards(review)...)
	if newLimit > 0 {
		args = append(append([]any{}, scopeArgs...), newLimit)
		fresh, err := db.query(ctx, cardColumns+` WHERE 1=1`+scope+
			` AND c.state = 0 ORDER BY c.created ASC, c.id ASC LIMIT ?`, args...)
		if err != nil {
			return nil, err
		}
		out = append(out, scanCards(fresh)...)
	}
	return out, nil
}

func deckScope(path string) (string, []any) {
	if path == "" {
		return "", nil
	}
	return ` AND (d.path = ? OR d.path LIKE ? ESCAPE '\')`, []any{path, likePrefix(path) + "%"}
}

// CardByID reads one card with its note.
func (db *DB) CardByID(ctx context.Context, id string) (Card, error) {
	rows, err := db.query(ctx, cardColumns+` WHERE c.id = ?`, id)
	if err != nil {
		return Card{}, err
	}
	cards := scanCards(rows)
	if len(cards) == 0 {
		return Card{}, fmt.Errorf("store: no card %s", id)
	}
	return cards[0], nil
}

// AnswerCard stores the scheduling a rating produced together with the review
// that produced it, and returns the review's id so the answer can be undone.
func (db *DB) AnswerCard(ctx context.Context, before, after sched.Card, rating fsrs.Rating, duration time.Duration, now time.Time) (int64, error) {
	elapsed := 0.0
	if !before.LastReview.IsZero() {
		elapsed = now.Sub(before.LastReview).Hours() / 24
		if elapsed < 0 {
			elapsed = 0
		}
	}
	var note, deck string
	rows, err := db.query(ctx, `SELECT note, deck FROM cards WHERE id = ?`, before.ID)
	if err != nil {
		return 0, err
	}
	if len(rows.Values) > 0 {
		note = toStr(rows.Values[0][0])
		deck = toStr(rows.Values[0][1])
	}

	stmts := []sqliteStatement{
		{SQL: `UPDATE cards SET state = ?, due = ?, stability = ?, difficulty = ?, reps = ?,
		       lapses = ?, step = ?, scheduled = ?, last_review = ? WHERE id = ?`,
			Args: []any{int(after.State), unix(after.Due), after.Memory.Stability, after.Memory.Difficulty,
				after.Reps, after.Lapses, after.Step, after.ScheduledDays, unix(after.LastReview), before.ID}},
		{SQL: `INSERT INTO reviews(card, note, deck, rating, state, elapsed, stability, difficulty, scheduled, duration, at, day)
		       VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			Args: []any{before.ID, note, deck, int(rating), int(before.State), elapsed,
				before.Memory.Stability, before.Memory.Difficulty, before.ScheduledDays,
				duration.Milliseconds(), now.Unix(), dayKey(now)}},
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	results, err := db.sql.Transaction(ctx, stmts)
	if err != nil {
		return 0, fmt.Errorf("store: answer: %w", err)
	}
	if len(results) < 2 {
		return 0, nil
	}
	return results[1].LastInsertID, nil
}

// UndoAnswer removes a review and puts the card back as it was.
func (db *DB) UndoAnswer(ctx context.Context, reviewID int64, restore sched.Card) error {
	return db.runStatements(ctx, []sqliteStatement{
		{SQL: `DELETE FROM reviews WHERE id = ?`, Args: []any{reviewID}},
		{SQL: `UPDATE cards SET state = ?, due = ?, stability = ?, difficulty = ?, reps = ?,
		       lapses = ?, step = ?, scheduled = ?, last_review = ? WHERE id = ?`,
			Args: []any{int(restore.State), unix(restore.Due), restore.Memory.Stability, restore.Memory.Difficulty,
				restore.Reps, restore.Lapses, restore.Step, restore.ScheduledDays, unix(restore.LastReview), restore.ID}},
	})
}

// PostponeDeck moves every ready card of a deck subtree to tomorrow, so a
// session can be cut short without losing the day's progress.
func (db *DB) PostponeDeck(ctx context.Context, deckPath string, now time.Time) (int, error) {
	ids, err := db.DeckIDsUnder(ctx, deckPath)
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	tomorrow := now.Add(24 * time.Hour).Unix()
	placeholders := make([]string, len(ids))
	args := []any{tomorrow, now.Unix()}
	for i, id := range ids {
		placeholders[i] = "?"
		args = append(args, id)
	}
	res, err := db.exec(ctx,
		`UPDATE cards SET due = ? WHERE state <> 0 AND due <= ? AND deck IN (`+strings.Join(placeholders, ",")+`)`,
		args...)
	if err != nil {
		return 0, err
	}
	return int(res.Changes), nil
}
