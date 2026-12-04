// Package render turns the text a note stores into the HTML a card shows.
//
// The pipeline is deliberately server side: Markdown, cloze markers, LaTeX and
// syntax highlighting are all resolved in Go, so the page in the web view only
// swaps innerHTML and never needs a library, a font download or network. What
// comes out is sanitized against a whitelist, because a note may contain raw
// HTML and the page that shows it lives in an untrusted web view.
package render

import (
	"fmt"
	"strings"

	"openanki/internal/mathml"
)

// Side is which face of a card is shown.
type Side int

const (
	Question Side = iota
	Answer
)

// Model is how a note makes cards.
type Model string

const (
	Basic Model = "basic"
	Cloze Model = "cloze"
)

// Note is the content a card is rendered from.
type Note struct {
	Model   Model
	Front   string
	Back    string
	Text    string
	Extra   string
	Ordinal int
}

// Renderer holds the Markdown pipeline and the highlight styles.
type Renderer struct {
	md    *markdownPipeline
	theme *highlightThemes
}

// New builds a renderer. It is safe for concurrent use.
func New() *Renderer {
	return &Renderer{md: newMarkdownPipeline(), theme: newHighlightThemes()}
}

// Card returns the inner HTML of one side of a card.
func (r *Renderer) Card(n Note, side Side) string {
	var src string
	switch n.Model {
	case Cloze:
		src = maskCloze(n.Text, n.Ordinal, side)
		if side == Answer && strings.TrimSpace(n.Extra) != "" {
			src += "\n\n" + n.Extra
		}
	default:
		src = n.Front
		if side == Answer {
			if strings.TrimSpace(n.Back) != "" {
				src += "\n\n---\n\n" + n.Back
			}
			if strings.TrimSpace(n.Extra) != "" {
				src += "\n\n" + n.Extra
			}
		}
	}
	html := r.md.render(src)
	return annotateSpeak(Sanitize(html))
}

// Markdown renders a fragment of Markdown to sanitized HTML. It is for content
// that is not a card — an explanation a model streamed, for instance — so that
// it reads with the same typography, formulas and code as the card above it.
func (r *Renderer) Markdown(src string) string {
	if strings.TrimSpace(src) == "" {
		return ""
	}
	return annotateSpeak(Sanitize(r.md.render(src)))
}

// AudioFiles lists the sounds one side of a note plays, in the order they
// appear. The app uses it to play a card's audio by itself, or again at a
// keystroke, without rendering the card first.
func AudioFiles(n Note, side Side) []string {
	var parts []string
	switch n.Model {
	case Cloze:
		parts = append(parts, n.Text)
		if side == Answer {
			parts = append(parts, n.Extra)
		}
	default:
		parts = append(parts, n.Front)
		if side == Answer {
			parts = append(parts, n.Back, n.Extra)
		}
	}
	var out []string
	for _, p := range parts {
		out = append(out, audioNames(p)...)
	}
	return out
}

// audioNames reads the [sound:file] and {{audio:file}} tokens of a fragment.
func audioNames(src string) []string {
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

// Plain returns the text of a note without markup, for list previews and
// search results. Clozes keep their content and lose their markers, so a list
// reads like the sentence the card asks about.
func Plain(src string) string {
	var b strings.Builder
	for i := 0; i < len(src); {
		if strings.HasPrefix(src[i:], "{{c") {
			j := i + 3
			for j < len(src) && src[j] >= '0' && src[j] <= '9' {
				j++
			}
			if j > i+3 && strings.HasPrefix(src[j:], "::") {
				if body, rest, ok := cutCloze(src[j+2:]); ok {
					content, _ := splitHint(body)
					b.WriteString(" " + content + " ")
					i = len(src) - len(rest)
					continue
				}
			}
		}
		b.WriteByte(src[i])
		i++
	}
	s := b.String()
	s = strings.NewReplacer("**", "", "__", "", "`", "", "$", "", "~~", "", "|", " ").Replace(s)
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimLeft(line, "#>")
		line = strings.TrimSpace(line)
		if line == "" || line == "---" {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(strings.Fields(strings.Join(out, " ")), " ")
}

// HighlightCSS returns the stylesheet of both code themes, scoped by the
// page's data-theme attribute.
func (r *Renderer) HighlightCSS() string { return r.theme.CSS() }

// Math renders one LaTeX expression, for tests and for the settings preview.
func Math(tex string, display bool) string {
	out, err := mathml.Render(tex, display)
	if err != nil {
		return fmt.Sprintf("<code>%s</code>", tex)
	}
	return out
}
