// Package store keeps decks, notes, cards and review history in SQLite.
//
// Everything the app reads or writes goes through here, so that scheduling
// state is written in one transaction with the review that changed it and the
// statistics are derived from the same rows the scheduler sees.
package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
)

// DB is the application's database.
type DB struct {
	sql *sqlite.DB
	// mu serializes writes so that a note and its cards move together.
	mu sync.Mutex
}

// Open opens or creates the database at path, and applies the schema.
func Open(ctx context.Context, path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("store: create data directory: %w", err)
	}
	sql, err := sqlite.Open(ctx, path, sqlite.OpenOptions{BusyTimeout: 5 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("store: open %s: %w", path, err)
	}
	db := &DB{sql: sql}
	if err := db.migrate(ctx); err != nil {
		sql.Close()
		return nil, err
	}
	return db, nil
}

// Close closes the database.
func (db *DB) Close() error { return db.sql.Close() }

const schema = `
PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS info (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS decks (
	id       TEXT PRIMARY KEY,
	name     TEXT NOT NULL,
	parent   TEXT NOT NULL DEFAULT '',
	path     TEXT NOT NULL,
	position INTEGER NOT NULL DEFAULT 0,
	created  INTEGER NOT NULL,
	updated  INTEGER NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS decks_path ON decks(path);

CREATE TABLE IF NOT EXISTS notes (
	id      TEXT PRIMARY KEY,
	deck    TEXT NOT NULL,
	model   TEXT NOT NULL,
	front   TEXT NOT NULL DEFAULT '',
	back    TEXT NOT NULL DEFAULT '',
	text    TEXT NOT NULL DEFAULT '',
	extra   TEXT NOT NULL DEFAULT '',
	tags    TEXT NOT NULL DEFAULT '[]',
	tagtext TEXT NOT NULL DEFAULT '',
	search  TEXT NOT NULL DEFAULT '',
	created INTEGER NOT NULL,
	updated INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS notes_deck ON notes(deck);

CREATE TABLE IF NOT EXISTS cards (
	id         TEXT PRIMARY KEY,
	note       TEXT NOT NULL,
	deck       TEXT NOT NULL,
	ordinal    INTEGER NOT NULL DEFAULT 0,
	state      INTEGER NOT NULL DEFAULT 0,
	due        INTEGER NOT NULL DEFAULT 0,
	stability  REAL NOT NULL DEFAULT 0,
	difficulty REAL NOT NULL DEFAULT 0,
	reps       INTEGER NOT NULL DEFAULT 0,
	lapses     INTEGER NOT NULL DEFAULT 0,
	step       INTEGER NOT NULL DEFAULT 0,
	scheduled  INTEGER NOT NULL DEFAULT 0,
	last_review INTEGER NOT NULL DEFAULT 0,
	created    INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS cards_note ON cards(note);
CREATE INDEX IF NOT EXISTS cards_due ON cards(state, due);
CREATE INDEX IF NOT EXISTS cards_deck ON cards(deck);

CREATE TABLE IF NOT EXISTS reviews (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	card      TEXT NOT NULL,
	note      TEXT NOT NULL DEFAULT '',
	deck      TEXT NOT NULL,
	rating    INTEGER NOT NULL,
	state     INTEGER NOT NULL,
	elapsed   REAL NOT NULL DEFAULT 0,
	stability REAL NOT NULL DEFAULT 0,
	difficulty REAL NOT NULL DEFAULT 0,
	scheduled INTEGER NOT NULL DEFAULT 0,
	duration  INTEGER NOT NULL DEFAULT 0,
	at        INTEGER NOT NULL,
	day       TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS reviews_at ON reviews(at);
CREATE INDEX IF NOT EXISTS reviews_day ON reviews(day);

CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
`

func (db *DB) migrate(ctx context.Context) error {
	// Execute takes one statement, so the schema goes one by one.
	for _, stmt := range splitStatements(schema) {
		if _, err := db.sql.Execute(ctx, stmt); err != nil {
			return fmt.Errorf("store: migrate: %w\n%s", err, stmt)
		}
	}
	if _, err := db.sql.Execute(ctx, `INSERT OR IGNORE INTO info(key, value) VALUES('schema', '1')`); err != nil {
		return fmt.Errorf("store: migrate: %w", err)
	}
	return nil
}

func splitStatements(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		out = append(out, part)
	}
	return out
}

// ---------------------------------------------------------------------------
// Helpers

func (db *DB) exec(ctx context.Context, query string, args ...any) (sqlite.Result, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.sql.Execute(ctx, query, args...)
}

func (db *DB) query(ctx context.Context, query string, args ...any) (sqlite.Rows, error) {
	return db.sql.Query(ctx, query, args...)
}

func (db *DB) tx(ctx context.Context, stmts []sqlite.Statement) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	_, err := db.sql.Transaction(ctx, stmts)
	return err
}

func newID() string {
	var b [10]byte
	if _, err := rand.Read(b[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(b[:])
}

func toInt(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	case bool:
		if x {
			return 1
		}
		return 0
	case string:
		n, _ := strconv.ParseInt(x, 10, 64)
		return n
	case []byte:
		n, _ := strconv.ParseInt(string(x), 10, 64)
		return n
	}
	return 0
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int64:
		return float64(x)
	case int:
		return float64(x)
	}
	return 0
}

func toStr(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return ""
}

func unix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

func fromUnix(v int64) time.Time {
	if v == 0 {
		return time.Time{}
	}
	return time.Unix(v, 0)
}

func dayKey(t time.Time) string { return t.Local().Format("2006-01-02") }

// ---------------------------------------------------------------------------
// Settings

// Setting reads one value of the app's settings.
func (db *DB) Setting(ctx context.Context, key, fallback string) string {
	rows, err := db.query(ctx, `SELECT value FROM settings WHERE key = ?`, key)
	if err != nil || len(rows.Values) == 0 {
		return fallback
	}
	return toStr(rows.Values[0][0])
}

// SetSetting writes one value of the app's settings.
func (db *DB) SetSetting(ctx context.Context, key, value string) error {
	_, err := db.exec(ctx, `INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// SchemaVersion reports the version recorded when the database was created.
func (db *DB) SchemaVersion(ctx context.Context) string {
	return db.Setting(ctx, "schema", "0")
}

// ---------------------------------------------------------------------------
// Shared row shapes

// TagList encodes tags for storage and for LIKE matching.
func TagList(tags []string) (jsonText, searchText string) {
	clean := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t != "" {
			clean = append(clean, t)
		}
	}
	b, _ := json.Marshal(clean)
	return string(b), " " + strings.Join(clean, " ") + " "
}

// ParseTags decodes the stored JSON list.
func ParseTags(s string) []string {
	var out []string
	if s == "" {
		return nil
	}
	_ = json.Unmarshal([]byte(s), &out)
	return out
}

// searchText is what free-text search runs against: the note's visible text,
// lowercased.
func searchText(parts ...string) string {
	return strings.ToLower(strings.Join(parts, " "))
}

// sqliteStatement is one statement of a transaction.
type sqliteStatement = sqlite.Statement

// runStatements runs a batch atomically.
func (db *DB) runStatements(ctx context.Context, stmts []sqlite.Statement) error {
	if len(stmts) == 0 {
		return nil
	}
	if err := db.tx(ctx, stmts); err != nil {
		return fmt.Errorf("store: transaction: %w", err)
	}
	return nil
}
