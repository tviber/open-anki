package llm

import "strings"

// ExtractJSON finds the first JSON object or array in a model's answer.
//
// Models wrap structured output in prose or in a fenced block often enough
// that asking for JSON and calling json.Unmarshal on the raw text fails more
// than it should. This walks the text from the first brace to its match,
// skipping braces inside strings, so that both ```json fences and a sentence
// before the object are harmless.
func ExtractJSON(s string) (string, bool) {
	start := -1
	for i := 0; i < len(s); i++ {
		if s[i] == '{' || s[i] == '[' {
			start = i
			break
		}
	}
	if start < 0 {
		return "", false
	}
	open := s[start]
	closing := byte('}')
	if open == '[' {
		closing = ']'
	}
	depth := 0
	inString := false
	escaped := false
	for i := start; i < len(s); i++ {
		ch := s[i]
		if inString {
			switch {
			case escaped:
				escaped = false
			case ch == '\\':
				escaped = true
			case ch == '"':
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case open:
			depth++
		case closing:
			depth--
			if depth == 0 {
				return s[start : i+1], true
			}
		}
	}
	return "", false
}

// TrimAnswer cleans up a plain text answer: models like to wrap a whole answer
// in one fenced block, which a card would then show as code.
func TrimAnswer(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if i := strings.IndexByte(s, '\n'); i > 0 {
			s = s[i+1:]
		}
		s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	}
	return strings.TrimSpace(s)
}
