package ai

import (
	"encoding/json"
	"strings"

	"openanki/internal/llm"
)

// Draft is a card a model proposed and a person has not yet accepted. It is a
// value in the window's state, not a row: only the drafts that survive the
// preview become notes.
type Draft struct {
	// Type is "basic" or "cloze".
	Type  string
	Front string
	Back  string
	Text  string
	// Why says which missing prerequisite a breakdown card fills, "" for
	// cards made from material.
	Why  string
	Tags []string
}

// Title is a one-line summary for a list.
func (d Draft) Title() string {
	src := d.Front
	if d.Type == "cloze" {
		src = d.Text
	}
	return plain(src)
}

// plain strips the markup a list row should not show, and flattens formulas
// so that a title reads like prose instead of LaTeX.
func plain(s string) string {
	// Clozes go first: flattening math would eat the braces that mark them.
	var b strings.Builder
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], "{{c") {
			j := i + 3
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			if j > i+3 && strings.HasPrefix(s[j:], "::") {
				rest := s[j+2:]
				end := strings.Index(rest, "}}")
				if end >= 0 {
					body := rest[:end]
					if k := strings.Index(body, "::"); k >= 0 {
						body = body[:k]
					}
					b.WriteString(" " + body + " ")
					i = len(s) - len(rest) + end + 2
					continue
				}
			}
		}
		b.WriteByte(s[i])
		i++
	}
	out := stripMath(b.String())
	out = strings.ReplaceAll(out, "**", "")
	out = strings.ReplaceAll(out, "`", "")
	out = strings.Join(strings.Fields(out), " ")
	if len([]rune(out)) > 90 {
		out = string([]rune(out)[:90]) + "…"
	}
	return out
}

// rawCard is the shape asked of the model.
type rawCard struct {
	Type  string   `json:"type"`
	Front string   `json:"front"`
	Back  string   `json:"back"`
	Text  string   `json:"text"`
	Why   string   `json:"why"`
	Tags  []string `json:"tags"`
}

// decodeDrafts turns a model's answer into cards, keeping what is usable.
//
// This is where a hallucinated shape stops: a card with no question, a cloze
// without a blank, or the tenth copy of the same card never reaches the user's
// deck. The window still shows the drafts for review before they are saved.
func decodeDrafts(answer string, limit int) ([]Draft, error) {
	raw, ok := llm.ExtractJSON(answer)
	if !ok {
		return nil, errNoCards(answer)
	}
	var wrapper struct {
		Cards []rawCard `json:"cards"`
	}
	if err := json.Unmarshal([]byte(raw), &wrapper); err != nil {
		var list []rawCard
		if err2 := json.Unmarshal([]byte(raw), &list); err2 != nil {
			return nil, errNoCards(answer)
		}
		wrapper.Cards = list
	}
	return normalizeDrafts(wrapper.Cards, limit), nil
}

// errNoCards explains a failure in terms the user can act on.
func errNoCards(answer string) error {
	s := strings.TrimSpace(answer)
	if s == "" {
		return llm.ErrEmpty
	}
	if len(s) > 160 {
		s = s[:160] + "…"
	}
	return &ShapeError{Answer: s}
}

// ShapeError is returned when the model answered, but not with cards.
type ShapeError struct{ Answer string }

func (e *ShapeError) Error() string {
	return "模型没有按要求返回卡片 JSON，请重试或换一个模型。原始回答：" + e.Answer
}

// normalizeDrafts cleans, dedupes and caps what the model proposed.
func normalizeDrafts(raw []rawCard, limit int) []Draft {
	if limit <= 0 {
		limit = 12
	}
	var out []Draft
	seen := map[string]bool{}
	for _, r := range raw {
		d := Draft{
			Type:  strings.ToLower(strings.TrimSpace(r.Type)),
			Front: strings.TrimSpace(r.Front),
			Back:  strings.TrimSpace(r.Back),
			Text:  strings.TrimSpace(r.Text),
			Why:   strings.TrimSpace(r.Why),
			Tags:  cleanTags(r.Tags),
		}
		// A cloze hiding in a basic card is still a cloze, and a cloze with
		// no blank is not a card at all.
		if d.Type == "" {
			switch {
			case hasCloze(d.Text):
				d.Type = "cloze"
			case d.Front != "":
				d.Type = "basic"
			default:
				continue
			}
		}
		if d.Type != "cloze" && d.Type != "basic" {
			if hasCloze(d.Text) {
				d.Type = "cloze"
			} else if d.Front != "" {
				d.Type = "basic"
			} else {
				continue
			}
		}
		if d.Type == "basic" && d.Front == "" && hasCloze(d.Text) {
			d.Type = "cloze"
		}
		switch d.Type {
		case "cloze":
			if !hasCloze(d.Text) {
				continue
			}
			d.Text = clip(d.Text, 1500)
			d.Front, d.Back = "", ""
		default:
			d.Type = "basic"
			if d.Front == "" {
				continue
			}
			d.Front = clip(d.Front, 600)
			d.Back = clip(d.Back, 1200)
			d.Text = ""
		}
		d.Why = clip(d.Why, 160)
		key := strings.ToLower(d.Front + "\x00" + d.Text)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, d)
		if len(out) >= limit {
			break
		}
	}
	return out
}

// hasCloze reports whether text holds at least one {{cN::…}} marker.
func hasCloze(text string) bool {
	for i := 0; i+4 < len(text); i++ {
		if text[i] != '{' || text[i+1] != '{' || text[i+2] != 'c' {
			continue
		}
		j := i + 3
		for j < len(text) && text[j] >= '0' && text[j] <= '9' {
			j++
		}
		if j > i+3 && strings.HasPrefix(text[j:], "::") && strings.Contains(text[j:], "}}") {
			return true
		}
	}
	return false
}

// stripMath removes the dollar signs of inline and display math and the
// backslash of LaTeX commands, keeping their names: $\sin\theta$ reads "sin
// theta". Grouping braces go too, since they carry no meaning in a title.
func stripMath(s string) string {
	var b strings.Builder
	inMath := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch == '$':
			inMath = !inMath
		case inMath && ch == '\\':
			j := i + 1
			for j < len(s) && (s[j] >= 'a' && s[j] <= 'z' || s[j] >= 'A' && s[j] <= 'Z') {
				j++
			}
			b.WriteString(s[i+1 : j])
			// A command glued to what follows needs the space LaTeX implied,
			// so that \sin\theta reads "sin theta" and \theta_1 stays
			// "theta_1".
			if j < len(s) && !isTightByte(s[j]) {
				b.WriteByte(' ')
			}
			i = j - 1
		case inMath && (ch == '{' || ch == '}'):
			// grouping only
		default:
			b.WriteByte(ch)
		}
	}
	return b.String()
}

func cleanTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(t), "#"))
		if t == "" || len([]rune(t)) > 12 {
			continue
		}
		out = append(out, t)
		if len(out) == 4 {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// isTightByte reports whether a character binds to the LaTeX command before
// it, so that converting a formula to text does not space out a subscript.
func isTightByte(b byte) bool {
	switch b {
	case '_', '^', '}', ')', ']', ',', '.', ';', ':', '\'', ' ', '=', '+', '-', '/', '*':
		return true
	}
	return false
}
