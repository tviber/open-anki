package store

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Deck is a node of the deck tree. Decks nest by path, with "::" between the
// names, so a deck's subtree is every deck whose path starts with its own.
type Deck struct {
	ID       string
	Name     string
	Parent   string
	Path     string
	Position int
	Created  time.Time
	Updated  time.Time
	Children []*Deck
}

// Depth is how many "::" separate this deck from a root deck.
func (d *Deck) Depth() int { return strings.Count(d.Path, "::") }

// Segments returns the names along the deck's path.
func (d *Deck) Segments() []string { return strings.Split(d.Path, "::") }

// Counts is how many cards a deck holds, by how soon they are wanted.
type Counts struct {
	New      int
	Learning int
	Due      int
	Total    int
}

// Ready is the number of cards the user can study now.
func (c Counts) Ready() int { return c.New + c.Learning + c.Due }

// Add sums two counts, for subtree totals.
func (c Counts) Add(o Counts) Counts {
	return Counts{New: c.New + o.New, Learning: c.Learning + o.Learning, Due: c.Due + o.Due, Total: c.Total + o.Total}
}

// Tree returns the decks as a forest, in name order, and a map by path.
func (db *DB) Tree(ctx context.Context) ([]*Deck, map[string]*Deck, error) {
	decks, err := db.Decks(ctx)
	if err != nil {
		return nil, nil, err
	}
	byPath := make(map[string]*Deck, len(decks))
	for _, d := range decks {
		byPath[d.Path] = d
	}
	var roots []*Deck
	for _, d := range decks {
		if d.Parent == "" {
			roots = append(roots, d)
			continue
		}
		parent, ok := byPath[d.Parent]
		if !ok {
			roots = append(roots, d)
			continue
		}
		parent.Children = append(parent.Children, d)
	}
	sortDecks(roots)
	return roots, byPath, nil
}

func sortDecks(list []*Deck) {
	sort.Slice(list, func(i, j int) bool {
		if list[i].Position != list[j].Position {
			return list[i].Position < list[j].Position
		}
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
	for _, d := range list {
		sortDecks(d.Children)
	}
}

// Decks returns every deck, ordered by path.
func (db *DB) Decks(ctx context.Context) ([]*Deck, error) {
	rows, err := db.query(ctx, `SELECT id, name, parent, path, position, created, updated FROM decks ORDER BY path`)
	if err != nil {
		return nil, fmt.Errorf("store: decks: %w", err)
	}
	out := make([]*Deck, 0, len(rows.Values))
	for _, r := range rows.Values {
		out = append(out, &Deck{
			ID:       toStr(r[0]),
			Name:     toStr(r[1]),
			Parent:   toStr(r[2]),
			Path:     toStr(r[3]),
			Position: int(toInt(r[4])),
			Created:  fromUnix(toInt(r[5])),
			Updated:  fromUnix(toInt(r[6])),
		})
	}
	return out, nil
}

// DeckByPath finds a deck, or nil.
func (db *DB) DeckByPath(ctx context.Context, path string) (*Deck, error) {
	rows, err := db.query(ctx, `SELECT id, name, parent, path, position, created, updated FROM decks WHERE path = ?`, path)
	if err != nil || len(rows.Values) == 0 {
		return nil, err
	}
	r := rows.Values[0]
	return &Deck{
		ID: toStr(r[0]), Name: toStr(r[1]), Parent: toStr(r[2]), Path: toStr(r[3]),
		Position: int(toInt(r[4])), Created: fromUnix(toInt(r[5])), Updated: fromUnix(toInt(r[6])),
	}, nil
}

// CreateDeck adds a deck under parentPath, creating the parents it needs.
func (db *DB) CreateDeck(ctx context.Context, parentPath, name string) (*Deck, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("store: a deck needs a name")
	}
	parentPath = strings.TrimSuffix(strings.TrimSpace(parentPath), "::")
	path := name
	if parentPath != "" {
		parent, err := db.ensureDeck(ctx, parentPath)
		if err != nil {
			return nil, err
		}
		path = parent.Path + "::" + name
	}
	now := time.Now()
	deck := &Deck{ID: newID(), Name: name, Parent: parentPath, Path: path, Created: now, Updated: now}
	_, err := db.exec(ctx, `INSERT INTO decks(id, name, parent, path, position, created, updated)
		VALUES(?, ?, ?, ?, 0, ?, ?)`,
		deck.ID, deck.Name, deck.Parent, deck.Path, unix(now), unix(now))
	if err != nil {
		return nil, fmt.Errorf("store: create deck %q: %w", path, err)
	}
	return deck, nil
}

// ensureDeck returns the deck at path, creating it and its ancestors.
func (db *DB) ensureDeck(ctx context.Context, path string) (*Deck, error) {
	if d, err := db.DeckByPath(ctx, path); err != nil || d != nil {
		return d, err
	}
	segments := strings.Split(path, "::")
	cur := ""
	var last *Deck
	for _, seg := range segments {
		parent := cur
		if parent != "" {
			cur = parent + "::" + seg
		} else {
			cur = seg
		}
		d, err := db.DeckByPath(ctx, cur)
		if err != nil {
			return nil, err
		}
		if d != nil {
			last = d
			continue
		}
		last, err = db.createDeckRaw(ctx, parent, seg, cur)
		if err != nil {
			return nil, err
		}
	}
	return last, nil
}

func (db *DB) createDeckRaw(ctx context.Context, parentPath, name, path string) (*Deck, error) {
	now := time.Now()
	d := &Deck{ID: newID(), Name: name, Parent: parentPath, Path: path, Created: now, Updated: now}
	_, err := db.exec(ctx, `INSERT INTO decks(id, name, parent, path, position, created, updated)
		VALUES(?, ?, ?, ?, 0, ?, ?)`, d.ID, d.Name, d.Parent, d.Path, unix(now), unix(now))
	if err != nil {
		return nil, fmt.Errorf("store: create deck %q: %w", path, err)
	}
	return d, nil
}

// RenameDeck renames a deck and moves its subtree to the new path.
func (db *DB) RenameDeck(ctx context.Context, id, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("store: a deck needs a name")
	}
	deck, err := db.deckByID(ctx, id)
	if err != nil || deck == nil {
		return fmt.Errorf("store: no deck %s", id)
	}
	oldPath := deck.Path
	newPath := name
	if deck.Parent != "" {
		parent, err := db.deckByID(ctx, deck.Parent)
		if err != nil || parent == nil {
			return fmt.Errorf("store: no parent deck of %s", deck.Path)
		}
		newPath = parent.Path + "::" + name
	}
	if newPath == oldPath {
		return nil
	}
	var stmts []sqliteStatement
	now := unix(time.Now())
	stmts = append(stmts, sqliteStatement{
		SQL:  `UPDATE decks SET name = ?, path = ?, updated = ? WHERE id = ?`,
		Args: []any{name, newPath, now, id},
	})
	// Children keep their names but take the new prefix.
	children, err := db.decksUnder(ctx, oldPath)
	if err != nil {
		return err
	}
	for _, c := range children {
		if c.ID == id {
			continue
		}
		moved := newPath + strings.TrimPrefix(c.Path, oldPath)
		parent := c.Parent
		if parent == oldPath {
			parent = newPath
		}
		stmts = append(stmts, sqliteStatement{
			SQL:  `UPDATE decks SET path = ?, parent = ?, updated = ? WHERE id = ?`,
			Args: []any{moved, parent, now, c.ID},
		})
	}
	return db.runStatements(ctx, stmts)
}

// DeleteDeck removes a deck, its subtree, and everything inside them.
func (db *DB) DeleteDeck(ctx context.Context, id string) error {
	deck, err := db.deckByID(ctx, id)
	if err != nil || deck == nil {
		return fmt.Errorf("store: no deck %s", id)
	}
	ids := []string{id}
	children, err := db.decksUnder(ctx, deck.Path)
	if err != nil {
		return err
	}
	for _, c := range children {
		if c.ID != id {
			ids = append(ids, c.ID)
		}
	}
	var stmts []sqliteStatement
	now := time.Now()
	for _, deckID := range ids {
		stmts = append(stmts,
			sqliteStatement{SQL: `DELETE FROM reviews WHERE deck = ?`, Args: []any{deckID}},
			sqliteStatement{SQL: `DELETE FROM cards WHERE deck = ?`, Args: []any{deckID}},
			sqliteStatement{SQL: `DELETE FROM notes WHERE deck = ?`, Args: []any{deckID}},
			sqliteStatement{SQL: `DELETE FROM decks WHERE id = ?`, Args: []any{deckID}},
		)
	}
	_ = now
	return db.runStatements(ctx, stmts)
}

// MoveDeck re-parents a deck, refusing to put a deck inside itself.
func (db *DB) MoveDeck(ctx context.Context, id, newParentPath string) error {
	deck, err := db.deckByID(ctx, id)
	if err != nil || deck == nil {
		return fmt.Errorf("store: no deck %s", id)
	}
	newParentPath = strings.TrimSuffix(strings.TrimSpace(newParentPath), "::")
	if newParentPath == deck.Path || strings.HasPrefix(newParentPath, deck.Path+"::") {
		return fmt.Errorf("store: a deck cannot move inside itself")
	}
	newPath := deck.Name
	if newParentPath != "" {
		parent, err := db.ensureDeck(ctx, newParentPath)
		if err != nil {
			return err
		}
		newPath = parent.Path + "::" + deck.Name
	}
	oldPath := deck.Path
	if newPath == oldPath {
		return nil
	}
	var stmts []sqliteStatement
	now := unix(time.Now())
	stmts = append(stmts, sqliteStatement{
		SQL:  `UPDATE decks SET parent = ?, path = ?, updated = ? WHERE id = ?`,
		Args: []any{newParentPath, newPath, now, id},
	})
	children, err := db.decksUnder(ctx, oldPath)
	if err != nil {
		return err
	}
	for _, c := range children {
		if c.ID == id {
			continue
		}
		moved := newPath + strings.TrimPrefix(c.Path, oldPath)
		parent := c.Parent
		if parent == oldPath {
			parent = newPath
		}
		stmts = append(stmts, sqliteStatement{
			SQL:  `UPDATE decks SET path = ?, parent = ?, updated = ? WHERE id = ?`,
			Args: []any{moved, parent, now, c.ID},
		})
	}
	return db.runStatements(ctx, stmts)
}

func (db *DB) deckByID(ctx context.Context, id string) (*Deck, error) {
	rows, err := db.query(ctx, `SELECT id, name, parent, path, position, created, updated FROM decks WHERE id = ?`, id)
	if err != nil || len(rows.Values) == 0 {
		return nil, err
	}
	r := rows.Values[0]
	return &Deck{
		ID: toStr(r[0]), Name: toStr(r[1]), Parent: toStr(r[2]), Path: toStr(r[3]),
		Position: int(toInt(r[4])), Created: fromUnix(toInt(r[5])), Updated: fromUnix(toInt(r[6])),
	}, nil
}

// decksUnder returns a deck and every deck below it.
func (db *DB) decksUnder(ctx context.Context, path string) ([]*Deck, error) {
	rows, err := db.query(ctx,
		`SELECT id, name, parent, path, position, created, updated FROM decks
		 WHERE path = ? OR path LIKE ? ESCAPE '\' ORDER BY path`,
		path, likePrefix(path)+"%")
	if err != nil {
		return nil, err
	}
	var out []*Deck
	for _, r := range rows.Values {
		out = append(out, &Deck{
			ID: toStr(r[0]), Name: toStr(r[1]), Parent: toStr(r[2]), Path: toStr(r[3]),
			Position: int(toInt(r[4])), Created: fromUnix(toInt(r[5])), Updated: fromUnix(toInt(r[6])),
		})
	}
	return out, nil
}

// DeckIDsUnder returns the ids of a deck subtree, by path.
func (db *DB) DeckIDsUnder(ctx context.Context, path string) ([]string, error) {
	if path == "" {
		return nil, nil
	}
	decks, err := db.decksUnder(ctx, path)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(decks))
	for _, d := range decks {
		out = append(out, d.ID)
	}
	return out, nil
}

// Counts reports how many cards each deck holds, ready or not.
func (db *DB) Counts(ctx context.Context, now time.Time) (map[string]Counts, error) {
	rows, err := db.query(ctx,
		`SELECT deck,
		        SUM(CASE WHEN state = 0 THEN 1 ELSE 0 END),
		        SUM(CASE WHEN state IN (1, 3) THEN 1 ELSE 0 END),
		        SUM(CASE WHEN state = 2 THEN 1 ELSE 0 END),
		        COUNT(*)
		 FROM cards GROUP BY deck`)
	if err != nil {
		return nil, err
	}
	nowUnix := now.Unix()
	all, err := db.query(ctx,
		`SELECT deck, state, due, COUNT(*) FROM cards WHERE state <> 0 GROUP BY deck, state, due`)
	if err != nil {
		return nil, err
	}
	out := map[string]Counts{}
	for _, r := range rows.Values {
		out[toStr(r[0])] = Counts{
			New:   int(toInt(r[1])),
			Total: int(toInt(r[4])),
		}
	}
	for _, r := range all.Values {
		deck := toStr(r[0])
		state := toInt(r[1])
		due := toInt(r[2])
		n := int(toInt(r[3]))
		c := out[deck]
		if due <= nowUnix {
			if state == 2 {
				c.Due += n
			} else {
				c.Learning += n
			}
		}
		out[deck] = c
	}
	return out, nil
}

// SubtreeCounts folds each deck's counts into its ancestors, by path, so that
// a parent shows what its whole subtree holds.
func SubtreeCounts(decks []*Deck, direct map[string]Counts) map[string]Counts {
	byPath := make(map[string]*Deck, len(decks))
	for _, d := range decks {
		byPath[d.Path] = d
	}
	out := make(map[string]Counts, len(decks))
	for _, d := range decks {
		out[d.Path] = direct[d.ID]
	}
	for _, d := range decks {
		for p := parentPath(d.Path); p != ""; p = parentPath(p) {
			if _, ok := byPath[p]; !ok {
				continue
			}
			out[p] = out[p].Add(direct[d.ID])
		}
	}
	return out
}

func parentPath(path string) string {
	if i := strings.LastIndex(path, "::"); i >= 0 {
		return path[:i]
	}
	return ""
}

func likePrefix(path string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(path + "::")
}
