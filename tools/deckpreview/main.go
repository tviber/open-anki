// Command deckpreview writes a static page of cards from the decks that ship
// with the app, rendered by the real card pipeline, so that content and
// typography can be checked in a browser without opening the app.
//
//	go run ./tools/deckpreview out.html [deck-path-prefix] [limit]
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"openanki/internal/media"
	"openanki/internal/render"
	"openanki/internal/store"
)

func main() {
	out := "decks-preview.html"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	prefix := ""
	if len(os.Args) > 2 {
		prefix = os.Args[2]
	}
	limit := 12
	if len(os.Args) > 3 {
		if n, err := strconv.Atoi(os.Args[3]); err == nil && n > 0 {
			limit = n
		}
	}

	ctx := context.Background()
	dir, err := os.MkdirTemp("", "deckpreview")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	db, err := store.Open(ctx, filepath.Join(dir, "preview.db"))
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if err := db.SeedLibrary(ctx, filepath.Join(dir, "media")); err != nil {
		panic(err)
	}

	rows, err := db.Notes(ctx, store.Query{DeckPath: prefix, Limit: limit})
	if err != nil {
		panic(err)
	}
	if len(rows) == 0 {
		fmt.Fprintln(os.Stderr, "no notes under", prefix)
		os.Exit(1)
	}

	raw, err := media.PageHTML()
	if err != nil {
		panic(err)
	}
	page := string(raw)
	start := strings.Index(page, "<style>")
	end := strings.Index(page, "</style>")
	if start < 0 || end < 0 {
		panic("no style block")
	}
	style := page[start+len("<style>") : end]

	r := render.New()
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html lang=\"zh-Hans\" data-theme=\"light\"><head><meta charset=\"utf-8\">")
	b.WriteString("<title>Cadence decks</title>")
	b.WriteString("<style>" + style + "</style>")
	b.WriteString("<style>" + r.HighlightCSS() + "</style>")
	b.WriteString(`<style>
	  html, body { overflow: auto; background: #f2f3f5; }
	  body { padding: 24px; }
	  .wrap { max-width: 860px; margin: 0 auto; display: grid; gap: 18px; }
	  .card { background: #fff; border: 1px solid #e6e8ec; border-radius: 14px; overflow: hidden; }
	  .cap { font: 500 11px ui-sans-serif, system-ui; color: #6b7280; padding: 10px 18px; border-bottom: 1px solid #eef0f3; background: #fafbfc; }
	  .stage { height: auto; padding: 22px 26px; }
	  .content { opacity: 1; transform: none; }
	</style></head><body><div class="wrap">`)

	for _, row := range rows {
		note := render.Note{
			Model: row.Model, Front: row.Front, Back: row.Back,
			Text: row.Text, Extra: row.Extra, Ordinal: 1,
		}
		for _, side := range []render.Side{render.Question, render.Answer} {
			label := row.DeckPath + " · "
			if side == render.Question {
				label += "问题"
			} else {
				label += "答案"
			}
			b.WriteString("<section class=\"card\"><div class=\"cap\">" + label + "</div>")
			b.WriteString("<div class=\"stage\"><div class=\"content\">" + r.Card(note, side) + "</div></div></section>")
		}
	}
	b.WriteString("</div></body></html>")

	if err := os.WriteFile(out, []byte(b.String()), 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("wrote %s (%d notes)\n", out, len(rows))
}
