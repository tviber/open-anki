package store

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"strings"

	"openanki/internal/render"
)

// The decks that ship with the app live in library/*.md, in the app's own
// Markdown deck format, so that they are both embedded in the binary and
// readable: copy a file out and it imports like any other deck.
//
//go:embed library
var libraryFS embed.FS

// LibraryVersion records the format of the shipped-library bookkeeping. Each
// file is tracked separately by content hash, so changing one file only
// revisits that file. Bump this when the import rules themselves change.
const LibraryVersion = "2"

const librarySettingPrefix = "library:"

func libraryFileKey(name string) string {
	return librarySettingPrefix + name
}

func libraryFileVersion(raw []byte) string {
	sum := sha256.Sum256(raw)
	return LibraryVersion + ":" + hex.EncodeToString(sum[:])
}

// SeedLibrary adds the decks that ship with the app and the sound they play.
// It is safe to call on every start.
//
// Each embedded file has its own version key, so an existing collection can
// receive files added in a later release. Notes are deduplicated by content:
// a deck the user already has is not overwritten, and a card they deleted is
// not silently resurrected while the file version is unchanged.
func (db *DB) SeedLibrary(ctx context.Context, mediaDir string) error {
	if err := writeLibraryMedia(mediaDir); err != nil {
		return err
	}
	entries, err := fs.ReadDir(libraryFS, "library")
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := libraryFS.ReadFile("library/" + e.Name())
		if err != nil {
			return err
		}
		key := libraryFileKey(e.Name())
		version := libraryFileVersion(raw)
		if db.Setting(ctx, key, "") == version {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".md")
		parsed := parseMarkdownNotes(string(raw), name)

		// Read each target deck once per file. The set is updated as notes
		// are inserted so two identical notes in one file cannot both win.
		have := map[string]map[noteSignature]bool{}
		for i := range parsed {
			p := &parsed[i]
			if have[p.DeckPath] == nil {
				existing, err := db.notesUnderPath(ctx, p.DeckPath)
				if err != nil {
					return fmt.Errorf("store: library %s: %w", e.Name(), err)
				}
				set := make(map[noteSignature]bool, len(existing))
				for _, n := range existing {
					set[noteSignatureOf(n)] = true
				}
				have[p.DeckPath] = set
			}
			sig := noteSignatureOf(p.Note)
			if have[p.DeckPath][sig] {
				continue
			}
			deck, err := db.ensureDeck(ctx, p.DeckPath)
			if err != nil {
				return fmt.Errorf("store: library %s: %w", e.Name(), err)
			}
			p.Deck = deck.ID
			if err := db.SaveNote(ctx, &p.Note); err != nil {
				return fmt.Errorf("store: library %s: %w", e.Name(), err)
			}
			have[p.DeckPath][sig] = true
		}
		if err := db.SetSetting(ctx, key, version); err != nil {
			return err
		}
	}
	return db.SetSetting(ctx, "library", LibraryVersion)
}

// RestoreLibrary imports any shipped deck the collection is missing, for the
// settings screen: it forgets the per-file versions so every file is checked
// again. Notes already in the collection are still skipped.
func (db *DB) RestoreLibrary(ctx context.Context, mediaDir string) error {
	entries, err := fs.ReadDir(libraryFS, "library")
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		if err := db.SetSetting(ctx, libraryFileKey(e.Name()), ""); err != nil {
			return err
		}
	}
	if err := db.SetSetting(ctx, "library", ""); err != nil {
		return err
	}
	return db.SeedLibrary(ctx, mediaDir)
}

// noteSignature is the content an imported card is identified by. Tags are
// deliberately excluded: if the learner edited them, the library must not
// overwrite that edit on upgrade.
type noteSignature struct {
	model       render.Model
	front, back string
	text, extra string
}

func noteSignatureOf(n Note) noteSignature {
	return noteSignature{
		model: n.Model,
		front: n.Front,
		back:  n.Back,
		text:  n.Text,
		extra: n.Extra,
	}
}

// notesUnderPath lists a deck and its children without the card summaries
// that Query adds, which is all the deduplication pass needs.
func (db *DB) notesUnderPath(ctx context.Context, path string) ([]Note, error) {
	rows, err := db.query(ctx, `SELECT `+noteColumns+` FROM notes n JOIN decks d ON d.id = n.deck
		WHERE d.path = ? OR d.path LIKE ? ESCAPE '\'`, path, likePrefix(path)+"%")
	if err != nil {
		return nil, err
	}
	out := make([]Note, 0, len(rows.Values))
	for _, r := range rows.Values {
		out = append(out, scanNote(r))
	}
	return out, nil
}
