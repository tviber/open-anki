// Command ttsgen pre-generates the pronunciation audio for every Japanese
// passage in the decks that ship with the app.
//
// The phone build cannot always reach Edge's speech service, so the shipped
// readings are generated once on a desktop, committed under
// internal/tts/seed, and embedded in the binary. The app then serves those
// bytes from its cache without a network request.
//
//	go run ./tools/ttsgen                 # generate into internal/tts/seed
//	go run ./tools/ttsgen -dry            # count the unique passages
//	go run ./tools/ttsgen -out /tmp/tts   # generate somewhere else
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"openanki/internal/render"
	"openanki/internal/store"
	"openanki/internal/tts"
)

func main() {
	out := flag.String("out", filepath.Join("internal", "tts", "seed"), "where to write cached MP3 files")
	dry := flag.Bool("dry", false, "list the unique passages without synthesizing")
	jobs := flag.Int("jobs", 4, "parallel synthesis requests")
	prefix := flag.String("deck", "", "only include decks under this path")
	limit := flag.Int("limit", 10000, "maximum notes to scan")
	flag.Parse()

	texts, err := shippedReadings(*prefix, *limit)
	if err != nil {
		fatal(err)
	}
	runes := 0
	for _, text := range texts {
		runes += len([]rune(text))
	}
	fmt.Printf("%d unique passages, %d runes\n", len(texts), runes)
	if *dry {
		for _, text := range texts {
			fmt.Println(text)
		}
		return
	}
	if len(texts) == 0 {
		fatal(fmt.Errorf("no passages found"))
	}
	if err := os.MkdirAll(*out, 0o700); err != nil {
		fatal(err)
	}

	service := tts.New(*out, tts.NewFallback(tts.NewEdge(), tts.NewBaidu(), tts.NewGoogle()))
	if err := generate(service, texts, *jobs); err != nil {
		fatal(err)
	}
	fmt.Printf("wrote %s\n", *out)
}

// shippedReadings renders both sides of every shipped note through the real
// card pipeline, then collects the same data-speak passages the card page
// would send to /speak. Rendering rather than scanning Markdown means furigana
// readings and kana runs are split exactly as the reader sees them.
func shippedReadings(prefix string, limit int) ([]string, error) {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "ttsgen-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)

	db, err := store.Open(ctx, filepath.Join(dir, "library.db"))
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := db.SeedLibrary(ctx, filepath.Join(dir, "media")); err != nil {
		return nil, err
	}
	rows, err := db.Notes(ctx, store.Query{DeckPath: prefix, Limit: limit})
	if err != nil {
		return nil, err
	}

	r := render.New()
	set := make(map[string]bool)
	for _, row := range rows {
		note := render.Note{
			Model: row.Model, Front: row.Front, Back: row.Back,
			Text: row.Text, Extra: row.Extra, Ordinal: 1,
		}
		for _, side := range []render.Side{render.Question, render.Answer} {
			for _, text := range speakAttributes(r.Card(note, side)) {
				normalized, err := tts.Normalize(text)
				if err != nil {
					continue
				}
				set[normalized] = true
			}
		}
	}
	out := make([]string, 0, len(set))
	for text := range set {
		out = append(out, text)
	}
	sort.Strings(out)
	return out, nil
}

func speakAttributes(src string) []string {
	nodes, err := html.ParseFragment(strings.NewReader(src),
		&html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		return nil
	}
	var out []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			for _, attr := range n.Attr {
				if strings.EqualFold(attr.Key, "data-speak") && strings.TrimSpace(attr.Val) != "" {
					out = append(out, attr.Val)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return out
}

func generate(service *tts.Service, texts []string, jobs int) error {
	if jobs < 1 {
		jobs = 1
	}
	ctx := context.Background()
	work := make(chan string)
	var mu sync.Mutex
	var failures []string
	var done int

	var wg sync.WaitGroup
	for i := 0; i < jobs; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for text := range work {
				if err := fetchWithRetry(ctx, service, text); err != nil {
					mu.Lock()
					failures = append(failures, fmt.Sprintf("%s: %v", text, err))
					mu.Unlock()
				}
				mu.Lock()
				done++
				if done%25 == 0 || done == len(texts) {
					fmt.Printf("%d/%d\n", done, len(texts))
				}
				mu.Unlock()
			}
		}()
	}
	for _, text := range texts {
		work <- text
	}
	close(work)
	wg.Wait()

	if len(failures) > 0 {
		return fmt.Errorf("%d passages failed:\n%s", len(failures), strings.Join(failures, "\n"))
	}
	return nil
}

func fetchWithRetry(ctx context.Context, service *tts.Service, text string) error {
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
		if _, _, err = service.Audio(ctx, text); err == nil {
			return nil
		}
	}
	return err
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "ttsgen:", err)
	os.Exit(1)
}
