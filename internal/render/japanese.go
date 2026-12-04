package render

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Japanese notes use two bracket notations that no other subject needs, and
// both are written the way a learner already meets them in dictionaries and
// in Anki decks:
//
//	漢字[かんじ]          a reading above the kanji (furigana)
//	がっこう[0]           the pitch accent of a kana word, drawn as a contour
//	学校[がっこう|0]       both at once
//
// The rewrite runs on the source, before Markdown, so it skips fenced blocks,
// indented code and inline code spans. Everything else with brackets is left
// alone: a link, a reference or a footnote never has kana, or a bare number,
// between the brackets.
//
// What the brackets attach to is deliberately narrow, so that a sentence does
// not turn into one long ruby: a reading attaches to the run of kanji right
// before it, and a bare accent number to the run of kana. A word with
// okurigana is written the way it is read, 食[た]べる.

func rewriteJapanese(src string) string {
	if !strings.Contains(src, "[") {
		return src
	}
	lines := strings.SplitAfter(src, "\n")
	fence := ""
	var b strings.Builder
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if fence == "" {
			if tok := fenceToken(trimmed); tok != "" {
				fence = tok
				b.WriteString(line)
				continue
			}
			if isIndentedCode(line) {
				b.WriteString(line)
				continue
			}
			b.WriteString(scanJapanese(line))
			continue
		}
		b.WriteString(line)
		if strings.HasPrefix(trimmed, fence) {
			fence = ""
		}
	}
	return b.String()
}

// scanJapanese rewrites the notations of one line of prose. The buffer keeps
// the text written so far, because a bracket applies to what precedes it.
func scanJapanese(line string) string {
	buf := make([]byte, 0, len(line))
	i := 0
	for i < len(line) {
		c := line[i]
		switch {
		case c == '`':
			n := 1
			for i+n < len(line) && line[i+n] == '`' {
				n++
			}
			tok := strings.Repeat("`", n)
			if end := strings.Index(line[i+n:], tok); end >= 0 {
				buf = append(buf, line[i:i+n+end+n]...)
				i += n + end + n
				continue
			}
			buf = append(buf, c)
			i++
		case c == '[':
			if html, size, base, ok := japaneseToken(line, i); ok && len(buf) >= len(base) &&
				string(buf[len(buf)-len(base):]) == base {
				buf = append(buf[:len(buf)-len(base)], html...)
				i += size
				continue
			}
			buf = append(buf, c)
			i++
		default:
			buf = append(buf, c)
			i++
		}
	}
	return string(buf)
}

// japaneseToken reads one notation that starts at the bracket at index i. It
// returns the HTML that replaces it, how many bytes of the line it covers, and
// the text before the bracket that the HTML now contains.
func japaneseToken(line string, i int) (html string, size int, base string, ok bool) {
	end := strings.IndexByte(line[i:], ']')
	if end < 0 {
		return "", 0, "", false
	}
	closing := i + end
	content := line[i+1 : closing]
	if content == "" {
		return "", 0, "", false
	}
	// A Markdown link or a reference follows the bracket: not ours.
	after := line[closing+1:]
	if strings.HasPrefix(after, "(") || strings.HasPrefix(after, "[") {
		return "", 0, "", false
	}

	reading, accent, hasAccent, ok := splitJapaneseContent(content)
	if !ok {
		return "", 0, "", false
	}
	before := line[:i]
	kanjiRun := trailingRun(before, isKanji)
	kanaRun := trailingRun(before, isKana)

	// A word written with okurigana, 食べる[たべる], ends in kana, so the run
	// of kanji right before the bracket is empty. The reading itself tells us
	// where the okurigana starts: it ends with the same kana, and what is left
	// is the reading of the kanji stem. 私[わたし] reads the same way, because
	// the particle は is written exactly like an okurigana.
	// A な-adjective is cited with its な, 好き[すきな], so the reading is one
	// kana longer than the word written before the bracket. The な belongs
	// after the word, not above it. This is checked first, because 好き ends in
	// kana and would otherwise be taken for okurigana.
	// The word must end in kana to qualify: 花[はな] is a plain word whose
	// reading merely ends in な, and only 好き[すきな] style citations, where
	// the written word stops short of the reading, carry the extra な.
	word := trailingRun(before, isKanaOrKanji)
	naTail := word != "" && strings.HasSuffix(reading, "な") &&
		trailingRun(word, isKana) != "" && !strings.HasSuffix(word, "な") &&
		utf8.RuneCountInString(reading) > utf8.RuneCountInString(trailingRun(word, isKana))

	stem, okuri := "", ""
	if !naTail && kanjiRun == "" && kanaRun != "" {
		if k := trailingRun(before[:len(before)-len(kanaRun)], isKanji); k != "" {
			stem, okuri = k, kanaRun
		}
	}
	// Only a reading that really ends with the kana may be split; anything
	// else is left alone rather than guessed at.
	canSplit := stem != "" && strings.HasSuffix(reading, okuri) &&
		utf8.RuneCountInString(reading) > utf8.RuneCountInString(okuri)

	var b strings.Builder
	switch {
	case reading != "" && hasAccent:
		switch {
		case naTail:
			base = word
			b.WriteString(rubyHTML(word, strings.TrimSuffix(reading, "な")))
			b.WriteString(escapeHTML("な"))
			b.WriteString(pitchMarkHTML(reading, accent))
		case kanjiRun != "":
			base = kanjiRun
			b.WriteString(rubyHTML(base, reading))
			b.WriteString(pitchMarkHTML(reading, accent))
		case canSplit:
			base = stem + okuri
			b.WriteString(rubyHTML(stem, strings.TrimSuffix(reading, okuri)))
			b.WriteString(escapeHTML(okuri))
			b.WriteString(pitchMarkHTML(reading, accent))
		default:
			return "", 0, "", false
		}
	case reading != "":
		switch {
		case naTail:
			base = word
			b.WriteString(rubyHTML(word, strings.TrimSuffix(reading, "な")))
			b.WriteString(escapeHTML("な"))
		case kanjiRun != "":
			base = kanjiRun
			b.WriteString(rubyHTML(base, reading))
		case canSplit:
			base = stem + okuri
			b.WriteString(rubyHTML(stem, strings.TrimSuffix(reading, okuri)))
			b.WriteString(escapeHTML(okuri))
		default:
			return "", 0, "", false
		}
	case hasAccent:
		// A bare number needs a kana word to draw: the morae are the reading.
		if kanaRun == "" {
			return "", 0, "", false
		}
		base = kanaRun
		b.WriteString(pitchWordHTML(base, accent))
	default:
		return "", 0, "", false
	}
	return b.String(), closing + 1 - i, base, true
}

// splitJapaneseContent reads what is between the brackets: a reading, an
// accent number, or a reading and a number separated by "|" or ":".
func splitJapaneseContent(content string) (reading string, accent int, hasAccent, ok bool) {
	sep := strings.IndexAny(content, "|:")
	if sep < 0 {
		switch {
		case isAllDigits(content):
			n, err := strconv.Atoi(content)
			if err != nil || n > 9 {
				return "", 0, false, false
			}
			return "", n, true, true
		case isAllKana(content):
			return content, 0, false, true
		}
		return "", 0, false, false
	}
	left, right := content[:sep], content[sep+1:]
	if left == "" || !isAllKana(left) || !isAllDigits(right) {
		return "", 0, false, false
	}
	n, err := strconv.Atoi(right)
	if err != nil || n > 9 {
		return "", 0, false, false
	}
	return left, n, true, true
}

// ---------------------------------------------------------------------------
// HTML

func rubyHTML(base, reading string) string {
	return `<ruby lang="ja">` + escapeHTML(base) +
		`<rp>（</rp><rt>` + escapeHTML(reading) + `</rt><rp>）</rp></ruby>`
}

// pitchWordHTML marks a kana word with its contour.
func pitchWordHTML(word string, accent int) string {
	return `<span class="pitch" lang="ja" title="` + escapeAttr(pitchLabel(word, accent)) + `">` +
		escapeHTML(word) + pitchImageHTML(word, accent) + `</span>`
}

// pitchMarkHTML adds only the contour, for a word that already has a reading
// above it.
func pitchMarkHTML(reading string, accent int) string {
	return `<span class="pitch" lang="ja" title="` + escapeAttr(pitchLabel(reading, accent)) + `">` +
		pitchImageHTML(reading, accent) + `</span>`
}

func pitchLabel(reading string, accent int) string {
	return fmt.Sprintf("%s：アクセント %d（%s）", reading, accent, pitchName(reading, accent))
}

// pitchName names the pattern the number describes, which is how a learner
// talks about it: 平板, 頭高, 中高, 尾高.
func pitchName(reading string, accent int) string {
	n := len(splitMorae(reading))
	switch {
	case accent <= 0:
		return "平板"
	case accent == 1:
		return "頭高"
	case n > 1 && accent >= n:
		return "尾高"
	default:
		return "中高"
	}
}

// pitchColor is a grey that reads on a light card and on a dark one: the
// contour is an image, so it cannot inherit the page's colors.
const pitchColor = "#8a8f9c"

func pitchImageHTML(reading string, accent int) string {
	svg, w, h := pitchSVG(reading, accent)
	if svg == "" {
		return ""
	}
	return fmt.Sprintf(
		`<img class="pitch-line" src="data:image/svg+xml;base64,%s" alt="%s" width="%d" height="%d">`+
			`<span class="pitch-num">%d</span>`,
		base64.StdEncoding.EncodeToString([]byte(svg)),
		escapeAttr(pitchLabel(reading, accent)), w, h, accent)
}

// pitchSVG draws the pitch of a reading: one dot per mora, high or low, joined
// by a line, with the fall the accent number marks.
func pitchSVG(reading string, accent int) (string, int, int) {
	morae := splitMorae(reading)
	n := len(morae)
	if n == 0 {
		return "", 0, 0
	}
	if accent < 0 {
		accent = 0
	}
	if accent > n {
		accent = n
	}

	const step, padL, padR = 15.0, 4.0, 4.0
	const yHigh, yLow = 6.0, 17.0
	width := padL + float64(n)*step + padR
	if accent == 0 {
		width += 10 // the pitch stays high on what follows
	}
	const height = 22.0

	level := func(i int) float64 { // i counts morae from 1
		high := false
		switch {
		case accent == 0:
			high = i >= 2
		case accent == 1:
			high = i == 1
		default:
			high = i >= 2 && i <= accent
		}
		if high {
			return yHigh
		}
		return yLow
	}
	x := func(i int) float64 { return padL + float64(i-1)*step + step/2 }

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`,
		int(width), int(height), int(width), int(height))
	points := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		points = append(points, fmt.Sprintf("%.1f,%.1f", x(i), level(i)))
	}
	fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="1.6" stroke-linejoin="round" stroke-linecap="round"/>`,
		strings.Join(points, " "), pitchColor)
	for i := 1; i <= n; i++ {
		r := 2.3
		if i == accent {
			r = 3.1 // the mora the fall starts after
		}
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s"/>`, x(i), level(i), r, pitchColor)
	}
	switch {
	case accent == 0:
		// Heiban: the pitch does not fall, so the line goes on.
		from := x(n) + 4
		to := from + 8
		fmt.Fprintf(&b, `<path d="M%.1f %.1f H %.1f" stroke="%s" stroke-width="1.4" stroke-dasharray="2 2" fill="none"/>`,
			from, yHigh, to-3, pitchColor)
		fmt.Fprintf(&b, `<path d="M%.1f %.1f l -4 -2.4 v 4.8 z" fill="%s"/>`, to, yHigh, pitchColor)
	case n > 1 && accent >= n:
		// Odaka: the fall comes after the last mora, where the line ends.
		fmt.Fprintf(&b, `<path d="M%.1f %.1f q 5 0 5 7" stroke="%s" stroke-width="1.6" fill="none" stroke-linecap="round"/>`,
			x(n)+3, yHigh, pitchColor)
	}
	b.WriteString(`</svg>`)
	return b.String(), int(width), int(height)
}

// ---------------------------------------------------------------------------
// Kana

// splitMorae cuts a reading into morae: a small kana belongs to the mora
// before it, while っ, ん and ー count as one mora each.
func splitMorae(reading string) []string {
	var out []string
	for _, r := range reading {
		if isSmallKana(r) && len(out) > 0 {
			out[len(out)-1] += string(r)
			continue
		}
		out = append(out, string(r))
	}
	return out
}

func isSmallKana(r rune) bool {
	switch r {
	case 'ぁ', 'ぃ', 'ぅ', 'ぇ', 'ぉ', 'ゃ', 'ゅ', 'ょ', 'ゎ',
		'ァ', 'ィ', 'ゥ', 'ェ', 'ォ', 'ャ', 'ュ', 'ョ', 'ヮ':
		return true
	}
	return false
}

func isHiragana(r rune) bool { return r >= 0x3041 && r <= 0x3096 }

func isKatakana(r rune) bool { return r >= 0x30A1 && r <= 0x30FA }

// isKanaOrKanji is true for any character a Japanese word is written with.
func isKanaOrKanji(r rune) bool { return isKana(r) || isKanji(r) }

func isKana(r rune) bool {
	switch {
	case isHiragana(r), isKatakana(r):
		return true
	case r == 0x30FC, r == 0x309D, r == 0x309E, r == 0x30FD, r == 0x30FE: // ー ゝゞ ヽヾ
		return true
	case r >= 0xFF66 && r <= 0xFF9D: // halfwidth katakana
		return true
	}
	return false
}

func isKanji(r rune) bool {
	switch {
	case r >= 0x4E00 && r <= 0x9FFF:
		return true
	case r >= 0x3400 && r <= 0x4DBF:
		return true
	case r >= 0xF900 && r <= 0xFAFF:
		return true
	case r == 0x3005 || r == 0x3006: // 々 〆
		return true
	}
	return false
}

func isAllKana(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !isKana(r) {
			return false
		}
	}
	return true
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// trailingRun returns the run of characters at the end of s that satisfy pred.
func trailingRun(s string, pred func(rune) bool) string {
	i := len(s)
	for i > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:i])
		if !pred(r) {
			break
		}
		i -= size
	}
	return s[i:]
}
