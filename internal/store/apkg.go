package store

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"

	"openanki/internal/render"
)

// importAPKG reads an Anki package: a zip holding a SQLite collection, the
// media index, and media files named by number.
//
// Two schemas are in the wild: the older one keeps everything in a single
// `col` row of JSON, the newer one spreads decks and note types over tables.
// Both are read here, and neither is trusted: a package the user downloads is
// just as much third-party content as an imported HTML card.
func (db *DB) importAPKG(ctx context.Context, path, mediaDir string) (ImportResult, error) {
	var res ImportResult

	dir, err := os.MkdirTemp("", "cadence-apkg-")
	if err != nil {
		return res, err
	}
	defer os.RemoveAll(dir)

	collection, mediaMap, err := extractAPKG(path, dir)
	if err != nil {
		return res, err
	}
	if collection == "" {
		return res, fmt.Errorf("这个 .apkg 里没有找到集合文件")
	}

	conn, err := sqlite.Open(ctx, collection, sqlite.OpenOptions{ReadOnly: true})
	if err != nil {
		return res, fmt.Errorf("打开集合失败：%w", err)
	}
	defer conn.Close()

	tables, err := listTables(ctx, conn)
	if err != nil {
		return res, err
	}

	src := apkgSource{
		db:        db,
		ctx:       ctx,
		conn:      conn,
		newSchema: tables["notetypes"] && tables["cards"] && tables["decks"],
	}
	if !src.newSchema && !tables["col"] {
		return res, fmt.Errorf("无法识别的集合结构")
	}
	if err := src.load(); err != nil {
		return res, err
	}
	res, err = src.importAll()
	if err != nil {
		return res, err
	}
	if err := copyAPKGMedia(dir, mediaDir, mediaMap); err != nil {
		return res, err
	}
	return res, nil
}

func extractAPKG(path, dir string) (collection string, media map[string]string, err error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return "", nil, fmt.Errorf("不是有效的 .apkg：%w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		name := filepath.Base(f.Name)
		switch {
		case name == "collection.anki2" || name == "collection.anki21":
			out := filepath.Join(dir, name)
			if err := writeZipFile(f, out); err != nil {
				return "", nil, err
			}
			collection = out
		case name == "media":
			rc, err := f.Open()
			if err != nil {
				return "", nil, err
			}
			raw, err := io.ReadAll(io.LimitReader(rc, 8<<20))
			rc.Close()
			if err != nil {
				return "", nil, err
			}
			media = map[string]string{}
			_ = json.Unmarshal(raw, &media)
		default:
			if _, err := strconv.Atoi(name); err == nil {
				if err := writeZipFile(f, filepath.Join(dir, name)); err != nil {
					return "", nil, err
				}
			}
		}
	}
	if collection == "" {
		if _, err := os.Stat(filepath.Join(dir, "collection.anki21b")); err == nil {
			return "", nil, fmt.Errorf("这是较新的 .anki21b 压缩集合，请从 Anki 导出为「支持旧版 Anki」的 .apkg")
		}
	}
	return collection, media, nil
}

func writeZipFile(f *zip.File, out string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	w, err := os.Create(out)
	if err != nil {
		return err
	}
	defer w.Close()
	_, err = io.Copy(w, io.LimitReader(rc, 512<<20))
	return err
}

func copyAPKGMedia(dir, mediaDir string, media map[string]string) error {
	if len(media) == 0 || mediaDir == "" {
		return nil
	}
	if err := os.MkdirAll(mediaDir, 0o755); err != nil {
		return err
	}
	for num, name := range media {
		if strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
			continue
		}
		src := filepath.Join(dir, num)
		data, err := os.ReadFile(src)
		if err != nil {
			continue
		}
		dst := filepath.Join(mediaDir, filepath.Base(name))
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func listTables(ctx context.Context, conn *sqlite.DB) (map[string]bool, error) {
	rows, err := conn.Query(ctx, `SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, r := range rows.Values {
		out[toStr(r[0])] = true
	}
	return out, nil
}

// apkgSource is one package being read.
type apkgSource struct {
	db        *DB
	ctx       context.Context
	conn      *sqlite.DB
	newSchema bool

	decks map[int64]string // did -> path
	// notes queued for insertion, by original note id
	notes   []apkgNote
	cards   []apkgCard
	models  map[int64]apkgModel
	created time.Time
}

type apkgModel struct {
	cloze  bool
	fields []string
}

type apkgNote struct {
	origID int64
	deck   string
	model  render.Model
	fields []string
	tags   []string
}

type apkgCard struct {
	noteID     int64
	ordinal    int
	state      int
	due        int64
	stability  float64
	difficulty float64
	reps       int
	lapses     int
	scheduled  int
}

func (s *apkgSource) load() error {
	s.decks = map[int64]string{}
	s.models = map[int64]apkgModel{}
	s.created = time.Now()
	if s.newSchema {
		return s.loadNewSchema()
	}
	return s.loadOldSchema()
}

func (s *apkgSource) loadOldSchema() error {
	rows, err := s.conn.Query(s.ctx, `SELECT decks, models, crt FROM col LIMIT 1`)
	if err != nil {
		return err
	}
	if len(rows.Values) == 0 {
		return fmt.Errorf("集合是空的")
	}
	decksJSON := toStr(rows.Values[0][0])
	modelsJSON := toStr(rows.Values[0][1])
	if crt := toInt(rows.Values[0][2]); crt > 0 {
		s.created = time.Unix(crt, 0)
	}

	var decks map[string]struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(decksJSON), &decks); err != nil {
		return fmt.Errorf("解析牌组失败：%w", err)
	}
	for id, d := range decks {
		n, _ := strconv.ParseInt(id, 10, 64)
		name := strings.ReplaceAll(d.Name, "\x1f", "::")
		if name == "" || name == "Default" {
			name = "Anki"
		}
		s.decks[n] = name
	}

	var models map[string]struct {
		Type int `json:"type"`
		Flds []struct {
			Name string `json:"name"`
		} `json:"flds"`
	}
	if err := json.Unmarshal([]byte(modelsJSON), &models); err != nil {
		return fmt.Errorf("解析卡片模板失败：%w", err)
	}
	for id, m := range models {
		n, _ := strconv.ParseInt(id, 10, 64)
		fields := make([]string, len(m.Flds))
		for i, f := range m.Flds {
			fields[i] = f.Name
		}
		s.models[n] = apkgModel{cloze: m.Type == 1, fields: fields}
	}

	notes, err := s.conn.Query(s.ctx, `SELECT id, mid, flds, tags FROM notes`)
	if err != nil {
		return err
	}
	for _, r := range notes.Values {
		id := toInt(r[0])
		model := s.models[toInt(r[1])]
		s.notes = append(s.notes, apkgNote{
			origID: id,
			model:  model.render(),
			fields: strings.Split(toStr(r[2]), "\x1f"),
			tags:   parseAnkiTags(toStr(r[3])),
		})
	}

	cards, err := s.conn.Query(s.ctx, `SELECT nid, did, ord, type, queue, due, ivl, factor, reps, lapses FROM cards`)
	if err != nil {
		return err
	}
	for _, r := range cards.Values {
		card := apkgCard{
			noteID:  toInt(r[0]),
			ordinal: int(toInt(r[2])),
		}
		deck := s.decks[toInt(r[1])]
		if deck == "" {
			deck = "Anki"
		}
		card.state, card.due, card.scheduled, card.stability, card.difficulty =
			mapAnkiSchedule(toInt(r[3]), toInt(r[4]), toInt(r[5]), toInt(r[6]), toInt(r[7]), s.created)
		card.reps = int(toInt(r[8]))
		card.lapses = int(toInt(r[9]))
		// The deck travels with the note in this app, so the note takes the
		// deck of its first card.
		s.setNoteDeck(card.noteID, deck)
		s.cards = append(s.cards, card)
	}
	return nil
}

func (s *apkgSource) loadNewSchema() error {
	rows, err := s.conn.Query(s.ctx, `SELECT id, name FROM decks`)
	if err != nil {
		return err
	}
	for _, r := range rows.Values {
		name := strings.ReplaceAll(toStr(r[1]), "\x1f", "::")
		if name == "" || name == "Default" {
			name = "Anki"
		}
		s.decks[toInt(r[0])] = name
	}

	notes, err := s.conn.Query(s.ctx, `SELECT id, mid, flds, tags FROM notes`)
	if err != nil {
		return err
	}
	for _, r := range notes.Values {
		fields := strings.Split(toStr(r[2]), "\x1f")
		cloze := false
		for _, f := range fields {
			if strings.Contains(f, "{{c") {
				cloze = true
				break
			}
		}
		model := render.Basic
		if cloze {
			model = render.Cloze
		}
		s.notes = append(s.notes, apkgNote{
			origID: toInt(r[0]),
			model:  model,
			fields: fields,
			tags:   parseAnkiTags(toStr(r[3])),
		})
	}

	cards, err := s.conn.Query(s.ctx, `SELECT nid, did, ord, type, queue, due, stability, difficulty, reps, lapses FROM cards`)
	if err != nil {
		return err
	}
	for _, r := range cards.Values {
		card := apkgCard{noteID: toInt(r[0]), ordinal: int(toInt(r[2]))}
		deck := s.decks[toInt(r[1])]
		if deck == "" {
			deck = "Anki"
		}
		typ := toInt(r[3])
		switch typ {
		case 0:
			card.state = 0
		case 2:
			card.state = 2
			card.stability = toFloat(r[6])
			card.difficulty = toFloat(r[7])
			if card.stability <= 0 {
				card.stability = 1
			}
			if card.difficulty <= 0 {
				card.difficulty = 5
			}
			days := toInt(r[5]) - time.Now().Unix()/86400
			if days < 1 {
				days = 1
			}
			card.scheduled = int(days)
			card.due = time.Now().AddDate(0, 0, int(days)).Unix()
		default:
			card.state = 1
			card.due = time.Now().Unix()
		}
		card.reps = int(toInt(r[8]))
		card.lapses = int(toInt(r[9]))
		s.setNoteDeck(card.noteID, deck)
		s.cards = append(s.cards, card)
	}
	return nil
}

func (s *apkgSource) setNoteDeck(noteID int64, deck string) {
	for i := range s.notes {
		if s.notes[i].origID == noteID {
			if s.notes[i].deck == "" {
				s.notes[i].deck = deck
			}
			return
		}
	}
}

// mapAnkiSchedule turns the old schema's numbers into what this app stores.
// Anki keeps a review card's due date as days since the collection was made.
func mapAnkiSchedule(typ, queue, due, ivl, factor int64, created time.Time) (state int, dueUnix int64, scheduled int, stability, difficulty float64) {
	now := time.Now()
	switch typ {
	case 0:
		return 0, 0, 0, 0, 0
	case 2:
		if queue < 0 {
			return 2, now.Unix(), int(ivl), 1, 5
		}
		dueTime := created.AddDate(0, 0, int(due))
		days := int(time.Until(dueTime).Hours() / 24)
		if days < 1 {
			days = 1
			dueTime = now.AddDate(0, 0, 1)
		}
		stability := float64(ivl)
		if stability < 1 {
			stability = 1
		}
		difficulty := 5.0
		if factor > 0 {
			// Anki's ease factor runs from 1300 to 2500 per mille; a lower
			// ease means a harder card.
			difficulty = 11 - float64(factor)/250
			if difficulty < 1 {
				difficulty = 1
			}
			if difficulty > 10 {
				difficulty = 10
			}
		}
		return 2, dueTime.Unix(), days, stability, difficulty
	default:
		return 1, now.Unix(), 0, 0, 0
	}
}

func parseAnkiTags(s string) []string {
	var out []string
	for _, t := range strings.Fields(s) {
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func (m apkgModel) render() render.Model {
	if m.cloze {
		return render.Cloze
	}
	return render.Basic
}

func (s *apkgSource) importAll() (ImportResult, error) {
	var res ImportResult
	if len(s.notes) == 0 {
		return res, fmt.Errorf("这个包里没有笔记")
	}
	deckIDs := map[string]string{}
	noteIDs := map[int64]string{}

	for _, n := range s.notes {
		path := n.deck
		if path == "" {
			path = "Anki"
		}
		id, ok := deckIDs[path]
		if !ok {
			deck, err := s.db.ensureDeck(s.ctx, path)
			if err != nil {
				return res, err
			}
			id = deck.ID
			deckIDs[path] = id
			res.Decks++
		}
		note := &Note{Deck: id, Model: n.model, Tags: n.tags}
		if n.model == render.Cloze {
			note.Text = firstField(n.fields)
			if len(n.fields) > 1 {
				note.Extra = n.fields[1]
			}
		} else {
			note.Front = firstField(n.fields)
			if len(n.fields) > 1 {
				note.Back = n.fields[1]
			}
		}
		if err := s.db.SaveNote(s.ctx, note); err != nil {
			return res, err
		}
		noteIDs[n.origID] = note.ID
		res.Notes++
	}

	for _, c := range s.cards {
		noteID, ok := noteIDs[c.noteID]
		if !ok {
			continue
		}
		cards, err := s.db.cardsOfNote(s.ctx, noteID)
		if err != nil {
			continue
		}
		for _, card := range cards {
			if card.Ordinal != c.ordinal {
				continue
			}
			if err := s.db.RestoreSchedule(s.ctx, card.ID, c.state, c.due, c.stability,
				c.difficulty, c.reps, c.lapses, c.scheduled, 0); err != nil {
				return res, err
			}
			res.Cards++
		}
	}
	return res, nil
}

func firstField(fields []string) string {
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}
