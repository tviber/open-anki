package render

import (
	"strings"
	"testing"
)

func TestCardBasics(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: "What is **2 + 2**?", Back: "4"}, Answer)
	for _, want := range []string{"<strong>2 + 2</strong>", "4"} {
		if !strings.Contains(got, want) {
			t.Errorf("answer side missing %q in:\n%s", want, got)
		}
	}
	q := r.Card(Note{Model: Basic, Front: "What is **2 + 2**?", Back: "4"}, Question)
	if strings.Contains(q, "<strong>") == false && !strings.Contains(q, "2 + 2") {
		t.Errorf("question side lost its text: %s", q)
	}
	if strings.Contains(q, ">4<") {
		t.Errorf("question side leaked the answer: %s", q)
	}
}

func TestMath(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: `Euler wrote $e^{i\pi} + 1 = 0$ and

$$
\frac{a}{b} = \sqrt{c}
$$`}, Question)
	if !strings.Contains(got, "<math") {
		t.Fatalf("no MathML in:\n%s", got)
	}
	if !strings.Contains(got, `<mfrac>`) || !strings.Contains(got, `<msqrt>`) {
		t.Errorf("display math lost structure:\n%s", got)
	}
	if !strings.Contains(got, `display="block"`) {
		t.Errorf("display math not marked as block:\n%s", got)
	}
}

func TestMathLeavesCodeAlone(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: "```sh\necho $HOME and $PATH\n```\n\ninline `$x$` too"}, Question)
	if strings.Contains(got, "<math") {
		t.Errorf("code span was treated as math:\n%s", got)
	}
	if !strings.Contains(got, "$HOME") {
		t.Errorf("shell variable lost:\n%s", got)
	}
}

func TestCloze(t *testing.T) {
	n := Note{Model: Cloze, Text: "The capital of {{c1::France::country}} is {{c1::Paris}}.", Ordinal: 1}
	r := New()
	q := r.Card(n, Question)
	if strings.Contains(q, "Paris") {
		t.Errorf("question leaked the cloze answer: %s", q)
	}
	if !strings.Contains(q, "country") {
		t.Errorf("hint missing: %s", q)
	}
	a := r.Card(n, Answer)
	if !strings.Contains(a, "Paris") || !strings.Contains(a, `class="cloze`) {
		t.Errorf("answer did not reveal the cloze: %s", a)
	}
}

func TestSanitizeStripsScripts(t *testing.T) {
	got := Sanitize(`<p onclick="x()">hi<script>alert(1)</script><a href="javascript:alert(1)">l</a><img src="media/a.png"></p>`)
	if strings.Contains(got, "script") || strings.Contains(got, "onclick") || strings.Contains(got, "javascript:") {
		t.Errorf("dangerous markup survived: %s", got)
	}
	if !strings.Contains(got, `src="media/a.png"`) {
		t.Errorf("media image dropped: %s", got)
	}
}

func TestAudioButton(t *testing.T) {
	r := New()
	got := r.Card(Note{Model: Basic, Front: "[sound:hello.mp3]"}, Question)
	if !strings.Contains(got, `class="audio"`) || !strings.Contains(got, `data-src="media/hello.mp3"`) {
		t.Errorf("audio token not rewritten: %s", got)
	}
	if !strings.Contains(got, "button") {
		t.Fatalf("button dropped by the sanitizer: %s", got)
	}
	if !strings.Contains(got, `<span class="audio-icon" aria-hidden="true"></span>`) {
		t.Errorf("audio icon is not an empty vector target: %s", got)
	}
}

func TestClozeOrdinals(t *testing.T) {
	got := ClozeOrdinals("{{c1::a}} {{c2::b}} {{c1::c}}")
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("ordinals = %v, want [1 2]", got)
	}
	if got := ClozeOrdinals("no clozes"); len(got) != 1 || got[0] != 1 {
		t.Errorf("ordinals = %v, want [1]", got)
	}
}
