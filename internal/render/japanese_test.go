package render

import (
	"strings"
	"testing"
)

func TestFurigana(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: "日本語[にほんご]"}, Question)
	if !strings.Contains(got, "<ruby") || !strings.Contains(got, "<rt>にほんご</rt>") {
		t.Fatalf("no reading above the kanji:\n%s", got)
	}
	if !strings.Contains(got, ">日本語<") {
		t.Errorf("the kanji themselves were lost:\n%s", got)
	}
}

func TestFuriganaCoversOnlyTheKanjiBeforeIt(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: "私は学生[がくせい]です。"}, Question)
	if !strings.Contains(got, ">学生<") {
		t.Fatalf("ruby did not attach to the kanji run:\n%s", got)
	}
	if strings.Contains(got, ">私は学生<") {
		t.Errorf("ruby swallowed the particle before it:\n%s", got)
	}
}

func TestFuriganaInOkuriganaWord(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: "食[た]べる"}, Question)
	if !strings.Contains(got, ">食<") || !strings.Contains(got, "<rt>た</rt>") {
		t.Errorf("okurigana word lost its reading:\n%s", got)
	}
}

func TestPitchAccent(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: "がっこう[0]"}, Question)
	for _, want := range []string{`class="pitch"`, "data:image/svg+xml;base64,", "平板", `class="pitch-num">0<`} {
		if !strings.Contains(got, want) {
			t.Errorf("pitch accent card is missing %q:\n%s", want, got)
		}
	}
	if !strings.Contains(got, ">がっこう<") {
		t.Errorf("the word itself was lost:\n%s", got)
	}
}

func TestPitchAccentWithReading(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: "学校[がっこう|0]"}, Question)
	if !strings.Contains(got, "<rt>がっこう</rt>") {
		t.Fatalf("combined notation lost its reading:\n%s", got)
	}
	if !strings.Contains(got, `class="pitch-line"`) {
		t.Errorf("combined notation lost its contour:\n%s", got)
	}
	// The colon separator is accepted too, so a table cell survives.
	table := r.Card(Note{Model: Basic, Front: "| 词 | 音调 |\n| --- | --- |\n| 学校[がっこう:0] | 平板 |"}, Question)
	if !strings.Contains(table, `class="pitch-line"`) {
		t.Errorf("colon separator was not read inside a table:\n%s", table)
	}
}

func TestPitchPatternNames(t *testing.T) {
	cases := []struct {
		reading string
		accent  int
		want    string
	}{
		{"がっこう", 0, "平板"},
		{"はし", 1, "頭高"},
		{"あめ", 2, "尾高"},
		{"おんがく", 3, "中高"},
	}
	for _, c := range cases {
		if got := pitchName(c.reading, c.accent); got != c.want {
			t.Errorf("pitchName(%q, %d) = %q, want %q", c.reading, c.accent, got, c.want)
		}
	}
}

func TestMorae(t *testing.T) {
	cases := []struct {
		reading string
		want    int
	}{
		{"がっこう", 4},
		{"きゃく", 2},
		{"がっこう", 4},
		{"ラーメン", 4},
		{"ちょっと", 3},
	}
	for _, c := range cases {
		if got := len(splitMorae(c.reading)); got != c.want {
			t.Errorf("splitMorae(%q) has %d morae, want %d", c.reading, got, c.want)
		}
	}
}

func TestJapaneseLeavesMarkdownAlone(t *testing.T) {
	r := New()
	src := "看 [这个链接](https://example.com) 和 [引用][1]，以及 `漢字[かんじ]`。\n\n```\n日本語[にほんご]\n```\n"
	got := r.Card(Note{Model: Basic, Front: src}, Question)
	if strings.Contains(got, "<ruby") {
		t.Errorf("a link, a reference or code was rewritten:\n%s", got)
	}
	if !strings.Contains(got, `href="https://example.com"`) {
		t.Errorf("the link was lost:\n%s", got)
	}
	if !strings.Contains(got, "漢字[かんじ]") {
		t.Errorf("the code span was rewritten:\n%s", got)
	}
}

func TestSanitizeKeepsRuby(t *testing.T) {
	got := Sanitize(`<ruby lang="ja">漢<rp>（</rp><rt>かん</rt><rp>）</rp></ruby>`)
	if !strings.Contains(got, "<ruby") || !strings.Contains(got, "<rt>かん</rt>") {
		t.Errorf("ruby did not survive the sanitizer: %s", got)
	}
}

func TestAudioFiles(t *testing.T) {
	n := Note{Model: Basic, Front: "听 [sound:a.wav] 再听 {{audio:b.mp3}}", Back: "[sound:c.wav]", Extra: "[sound:d.wav]"}
	if got := AudioFiles(n, Question); len(got) != 2 || got[0] != "a.wav" || got[1] != "b.mp3" {
		t.Errorf("question side = %v", got)
	}
	if got := AudioFiles(n, Answer); len(got) != 4 || got[2] != "c.wav" || got[3] != "d.wav" {
		t.Errorf("answer side = %v", got)
	}
	cloze := Note{Model: Cloze, Text: "音 [sound:e.wav] {{c1::高}}", Extra: "[sound:f.wav]"}
	if got := AudioFiles(cloze, Question); len(got) != 1 || got[0] != "e.wav" {
		t.Errorf("cloze question side = %v", got)
	}
	if got := AudioFiles(cloze, Answer); len(got) != 2 || got[1] != "f.wav" {
		t.Errorf("cloze answer side = %v", got)
	}
}

func TestFuriganaOnOkuriganaWordWithPitch(t *testing.T) {
	r := New()
	// 食べる ends in kana, so the reading must be split: 食[た]べる.
	got := r.Card(Note{Model: Basic, Front: "食べる[たべる|2]"}, Answer)
	if !strings.Contains(got, ">食<") || !strings.Contains(got, "<rt>た</rt>") {
		t.Fatalf("okurigana word lost its reading:/n%s", got)
	}
	if !strings.Contains(got, "べる") {
		t.Errorf("the okurigana were lost:/n%s", got)
	}
	if !strings.Contains(got, `class="pitch"`) {
		t.Errorf("okurigana word lost its contour:/n%s", got)
	}
	if strings.Contains(got, "|2]") {
		t.Errorf("the notation was left unparsed:/n%s", got)
	}
}

func TestFuriganaOnNaAdjective(t *testing.T) {
	r := New()
	// A な-adjective is cited with its な: 好き[すきな|2] reads す above 好き.
	got := r.Card(Note{Model: Basic, Front: "好き[すきな|2]"}, Answer)
	if !strings.Contains(got, ">好き<") || !strings.Contains(got, "<rt>すき</rt>") {
		t.Fatalf("na-adjective lost its reading:/n%s", got)
	}
	if !strings.Contains(got, "な") {
		t.Errorf("the trailing な was lost:/n%s", got)
	}
	if strings.Contains(got, "|2]") {
		t.Errorf("the notation was left unparsed:/n%s", got)
	}
	// A word that already ends in な is not a な-adjective citation.
	got = r.Card(Note{Model: Basic, Front: "花[はな|2]"}, Answer)
	if !strings.Contains(got, "<rt>はな</rt>") {
		t.Errorf("a word ending in な lost its reading:/n%s", got)
	}
}

func TestFuriganaLeavesAParticleAlone(t *testing.T) {
	r := New()
	// 私は学生[がくせい|0]: the reading belongs to 学生, not to 私は学生.
	got := r.Card(Note{Model: Basic, Front: "私は学生[がくせい|0]"}, Answer)
	if !strings.Contains(got, ">学生<") {
		t.Fatalf("the reading did not attach to the kanji run:/n%s", got)
	}
	if strings.Contains(got, ">私は学生<") {
		t.Errorf("the reading swallowed the particle before it:/n%s", got)
	}
}

func TestSpeakAnnotationOnBareKanaAndWords(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: "こんにちは、日本語です。"}, Question)
	for _, want := range []string{
		`data-speak="こんにちは"`,
		`data-speak="日本語です"`,
		`class="ja-speak"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("speak annotation is missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, `data-speak="、"`) {
		t.Errorf("punctuation became a pronunciation target:\n%s", got)
	}
}

func TestSpeakAnnotationSkipsCodeLinksAndRt(t *testing.T) {
	r := New()
	src := "`かな` [リンク](https://example.com)\n\n```\nかな\n```\n\n漢字[かんじ]"
	got := r.Card(Note{Model: Basic, Front: src}, Question)
	if strings.Count(got, "data-speak") != 1 {
		t.Fatalf("only the ruby word should be a target:\n%s", got)
	}
	if !strings.Contains(got, `data-speak="かんじ"`) {
		t.Errorf("ruby reading was not used as the target:\n%s", got)
	}
	if strings.Contains(got, `<span class="ja-speak" lang="ja" data-speak="かんじ">`) {
		t.Errorf("the ruby itself was replaced instead of annotated:\n%s", got)
	}
}

func TestSpeakAnnotationCombinesMultipleRubyReadings(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: `<ruby lang="ja">漢<rt>かん</rt>字<rt>じ</rt></ruby>`}, Question)
	if !strings.Contains(got, `data-speak="かんじ"`) {
		t.Errorf("multiple ruby readings were not combined:\n%s", got)
	}
}

func TestSpeakAnnotationLeavesChineseProseAlone(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: "学习者今天复习了汉字和词汇。"}, Question)
	if strings.Contains(got, "data-speak") {
		t.Errorf("Chinese kanji-only prose became a Japanese speech target:\n%s", got)
	}
}
