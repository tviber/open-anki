package render

import (
	"bytes"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
)

// highlightThemes are the two palettes code blocks are colored with. Chroma
// tokenizes and emits classes; the colors live here so that light and dark are
// designed together and the page can switch between them without reloading.
type highlightThemes struct {
	light, dark *chroma.Style
}

func newHighlightThemes() *highlightThemes {
	return &highlightThemes{light: lightStyle(), dark: darkStyle()}
}

// CSS returns the stylesheet for both themes, scoped by a data-theme attribute
// on the root element.
func (h *highlightThemes) CSS() string {
	var b strings.Builder
	for _, scoped := range []struct {
		scope string
		style *chroma.Style
	}{
		{`[data-theme="light"]`, h.light},
		{`[data-theme="dark"]`, h.dark},
	} {
		var buf bytes.Buffer
		formatter := chromahtml.New(chromahtml.WithClasses(true))
		if err := formatter.WriteCSS(&buf, scoped.style); err != nil {
			continue
		}
		for _, line := range strings.Split(buf.String(), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			// Chroma writes a comment before each rule, so the selector is
			// not always first on the line.
			for _, sel := range []string{".chroma", ".bg "} {
				if at := strings.Index(line, sel); at >= 0 && strings.Contains(line, "{") {
					line = line[:at] + scoped.scope + " " + line[at:]
					break
				}
			}
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	return b.String()
}

// lightStyle is a quiet GitHub-like palette: warm reds for keywords, deep blue
// for strings, purple for calls.
func lightStyle() *chroma.Style {
	return chroma.MustNewStyle("cadence-light", chroma.StyleEntries{
		chroma.Background:          "#24292f",
		chroma.Comment:             "italic #6e7781",
		chroma.CommentPreproc:      "#8250df",
		chroma.Keyword:             "#cf222e",
		chroma.KeywordType:         "#953800",
		chroma.KeywordConstant:     "#0550ae",
		chroma.KeywordDeclaration:  "#cf222e",
		chroma.KeywordNamespace:    "#cf222e",
		chroma.Name:                "#24292f",
		chroma.NameAttribute:       "#0550ae",
		chroma.NameBuiltin:         "#953800",
		chroma.NameClass:           "#8250df",
		chroma.NameConstant:        "#0550ae",
		chroma.NameDecorator:       "#8250df",
		chroma.NameFunction:        "#8250df",
		chroma.NameTag:             "#116329",
		chroma.NameVariable:        "#953800",
		chroma.LiteralString:       "#0a3069",
		chroma.LiteralStringEscape: "#0550ae",
		chroma.LiteralStringRegex:  "#0a3069",
		chroma.LiteralNumber:       "#0550ae",
		chroma.Operator:            "#57606a",
		chroma.OperatorWord:        "#cf222e",
		chroma.Punctuation:         "#57606a",
		chroma.GenericDeleted:      "#82071e",
		chroma.GenericInserted:     "#116329",
		chroma.GenericHeading:      "bold #24292f",
		chroma.GenericSubheading:   "bold #24292f",
		chroma.GenericEmph:         "italic",
		chroma.GenericStrong:       "bold",
	})
}

// darkStyle is a Tokyo-Night-like palette that stays legible on a near-black
// surface without glowing.
func darkStyle() *chroma.Style {
	return chroma.MustNewStyle("cadence-dark", chroma.StyleEntries{
		chroma.Background:          "#c8d3f5",
		chroma.Comment:             "italic #636da6",
		chroma.CommentPreproc:      "#c099ff",
		chroma.Keyword:             "#c099ff",
		chroma.KeywordType:         "#4fd6be",
		chroma.KeywordConstant:     "#ff966c",
		chroma.KeywordDeclaration:  "#c099ff",
		chroma.KeywordNamespace:    "#c099ff",
		chroma.Name:                "#c8d3f5",
		chroma.NameAttribute:       "#4fd6be",
		chroma.NameBuiltin:         "#ff966c",
		chroma.NameClass:           "#ffc777",
		chroma.NameConstant:        "#ff966c",
		chroma.NameDecorator:       "#ffc777",
		chroma.NameFunction:        "#82aaff",
		chroma.NameTag:             "#ff757f",
		chroma.NameVariable:        "#c8d3f5",
		chroma.LiteralString:       "#c3e88d",
		chroma.LiteralStringEscape: "#4fd6be",
		chroma.LiteralStringRegex:  "#c3e88d",
		chroma.LiteralNumber:       "#ff966c",
		chroma.Operator:            "#89ddff",
		chroma.OperatorWord:        "#c099ff",
		chroma.Punctuation:         "#8b93b8",
		chroma.GenericDeleted:      "#ff757f",
		chroma.GenericInserted:     "#c3e88d",
		chroma.GenericHeading:      "bold #c8d3f5",
		chroma.GenericSubheading:   "bold #c8d3f5",
		chroma.GenericEmph:         "italic",
		chroma.GenericStrong:       "bold",
	})
}
