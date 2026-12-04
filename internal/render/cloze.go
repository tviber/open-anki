package render

import (
	"strconv"
	"strings"
)

// maskCloze replaces {{c1::text::hint}} markers with HTML: the card's own
// ordinal is hidden on the question side and highlighted on the answer side,
// while the other ordinals of the note stay readable, as they are in Anki.
func maskCloze(src string, ordinal int, side Side) string {
	var b strings.Builder
	for i := 0; i < len(src); {
		if strings.HasPrefix(src[i:], "{{c") {
			j := i + 3
			start := j
			for j < len(src) && src[j] >= '0' && src[j] <= '9' {
				j++
			}
			if j > start && strings.HasPrefix(src[j:], "::") {
				n, _ := strconv.Atoi(src[start:j])
				if body, rest, ok := cutCloze(src[j+2:]); ok {
					content, hint := splitHint(body)
					b.WriteString(clozeHTML(n, content, hint, ordinal, side))
					i = len(src) - len(rest)
					continue
				}
			}
		}
		b.WriteByte(src[i])
		i++
	}
	return b.String()
}

// cutCloze returns the content of a cloze and what follows its closing braces.
func cutCloze(s string) (body, rest string, ok bool) {
	depth := 0
	for i := 0; i+1 < len(s); i++ {
		switch {
		case s[i] == '{' && i+1 < len(s) && s[i+1] == '{':
			depth++
			i++
		case s[i] == '}' && i+1 < len(s) && s[i+1] == '}':
			if depth == 0 {
				return s[:i], s[i+2:], true
			}
			depth--
			i++
		}
	}
	return "", "", false
}

// splitHint separates the text of a cloze from its optional hint.
func splitHint(body string) (content, hint string) {
	depth := 0
	for i := 0; i+1 < len(body); i++ {
		if body[i] == '{' {
			depth++
		} else if body[i] == '}' {
			depth--
		}
		if depth == 0 && body[i] == ':' && body[i+1] == ':' {
			return body[:i], strings.TrimSpace(body[i+2:])
		}
	}
	return body, ""
}

func clozeHTML(n int, content, hint string, ordinal int, side Side) string {
	switch {
	case n == ordinal && side == Question:
		label := strings.Repeat("·", max(3, min(12, len([]rune(Plain(content))))))
		if hint != "" {
			label = "[" + hint + "]"
		}
		return `<mark class="cloze is-blank">` + escapeHTML(label) + `</mark>`
	case n == ordinal:
		return `<mark class="cloze is-revealed">` + content + `</mark>`
	default:
		return content
	}
}

// ClozeOrdinals returns the ordinals a cloze note defines, so that one note can
// make several cards.
func ClozeOrdinals(src string) []int {
	seen := map[int]bool{}
	var out []int
	for i := 0; i+2 < len(src); {
		if strings.HasPrefix(src[i:], "{{c") {
			j := i + 3
			start := j
			for j < len(src) && src[j] >= '0' && src[j] <= '9' {
				j++
			}
			if j > start && strings.HasPrefix(src[j:], "::") {
				if n, err := strconv.Atoi(src[start:j]); err == nil && n > 0 && !seen[n] {
					seen[n] = true
					out = append(out, n)
				}
			}
			i = j
			continue
		}
		i++
	}
	if len(out) == 0 {
		out = []int{1}
	}
	return out
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
