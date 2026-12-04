package render

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// annotateSpeak marks Japanese prose so the card page can offer a small
// pronunciation button on hover. It runs after sanitizing the rendered card,
// so it never trusts attributes from note HTML. Code, links, already-built
// audio controls and ruby readings are left alone.
func annotateSpeak(src string) string {
	if !containsJapanese(src) {
		return src
	}
	ctx := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(src), ctx)
	if err != nil {
		return src
	}
	changed := false
	for _, n := range nodes {
		markSpeakNode(n, &changed)
	}
	if !changed {
		return src
	}
	var b strings.Builder
	for _, n := range nodes {
		_ = html.Render(&b, n)
	}
	return b.String()
}

var speakSkip = map[string]bool{
	"a": true, "button": true, "code": true, "pre": true,
	"rt": true, "rp": true, "script": true, "style": true,
	"svg": true, "math": true, "annotation": true,
}

func markSpeakNode(n *html.Node, changed *bool) {
	switch n.Type {
	case html.TextNode:
		if markSpeakText(n) {
			*changed = true
		}
	case html.ElementNode:
		tag := strings.ToLower(n.Data)
		if tag == "ruby" {
			if reading := rubyReading(n); reading != "" {
				setAttr(n, "data-speak", reading)
				*changed = true
			}
			return
		}
		if speakSkip[tag] {
			return
		}
		for c := n.FirstChild; c != nil; {
			next := c.NextSibling
			markSpeakNode(c, changed)
			c = next
		}
	}
}

// rubyReading uses the annotation above the kanji rather than asking the voice
// to guess an ambiguous kanji reading. The <rt> text itself is not wrapped.
func rubyReading(n *html.Node) string {
	var b strings.Builder
	collectRubyReadings(n, &b)
	reading := strings.TrimSpace(b.String())
	if reading != "" {
		return reading
	}
	// A raw ruby without <rt> still has visible Japanese to speak.
	collectRubyBase(n, &b)
	return strings.TrimSpace(b.String())
}

func collectRubyReadings(n *html.Node, b *strings.Builder) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			switch c.DataAtom {
			case atom.Rt:
				collectText(c, b)
				continue
			case atom.Rp:
				continue
			}
		}
		collectRubyReadings(c, b)
	}
}

func collectRubyBase(n *html.Node, b *strings.Builder) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (c.DataAtom == atom.Rt || c.DataAtom == atom.Rp) {
			continue
		}
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
			continue
		}
		collectRubyBase(c, b)
	}
}

func collectText(n *html.Node, b *strings.Builder) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
			continue
		}
		if c.Type == html.ElementNode {
			collectText(c, b)
		}
	}
}

func markSpeakText(n *html.Node) bool {
	parts := speakParts(n.Data)
	hasJapanese := false
	for _, p := range parts {
		if p.speak && containsKana(p.text) {
			hasJapanese = true
			break
		}
	}
	if !hasJapanese || n.Parent == nil {
		return false
	}
	for _, p := range parts {
		if p.text == "" {
			continue
		}
		if !p.speak || !containsKana(p.text) {
			n.Parent.InsertBefore(&html.Node{Type: html.TextNode, Data: p.text}, n)
			continue
		}
		span := &html.Node{
			Type:     html.ElementNode,
			Data:     "span",
			DataAtom: atom.Span,
			Attr: []html.Attribute{
				{Key: "class", Val: "ja-speak"},
				{Key: "lang", Val: "ja"},
				{Key: "data-speak", Val: p.text},
			},
		}
		span.AppendChild(&html.Node{Type: html.TextNode, Data: p.text})
		n.Parent.InsertBefore(span, n)
	}
	n.Parent.RemoveChild(n)
	return true
}

type speakPart struct {
	text  string
	speak bool
}

const maxSpeakRunes = 240

func speakParts(text string) []speakPart {
	var parts []speakPart
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		speak := isSpeakRune(r)
		start := i
		for i < len(text) {
			r, size = utf8.DecodeRuneInString(text[i:])
			if isSpeakRune(r) != speak {
				break
			}
			i += size
		}
		part := text[start:i]
		if !speak {
			parts = append(parts, speakPart{text: part})
			continue
		}
		for utf8.RuneCountInString(part) > maxSpeakRunes {
			cut := runeByteIndex(part, maxSpeakRunes)
			parts = append(parts, speakPart{text: part[:cut], speak: true})
			part = part[cut:]
		}
		if part != "" {
			parts = append(parts, speakPart{text: part, speak: true})
		}
	}
	return parts
}

func runeByteIndex(s string, n int) int {
	i := 0
	for n > 0 && i < len(s) {
		_, size := utf8.DecodeRuneInString(s[i:])
		i += size
		n--
	}
	return i
}

func isSpeakRune(r rune) bool { return isKanaOrKanji(r) }

func containsJapanese(s string) bool {
	for _, r := range s {
		if isSpeakRune(r) {
			return true
		}
	}
	return false
}

func containsKana(s string) bool {
	for _, r := range s {
		if isKana(r) {
			return true
		}
	}
	return false
}

func setAttr(n *html.Node, key, value string) {
	for i := range n.Attr {
		if strings.EqualFold(n.Attr[i].Key, key) {
			n.Attr[i].Val = value
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: key, Val: value})
}
