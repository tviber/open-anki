package mathml

import (
	"strings"
	"testing"
)

func render(t *testing.T, tex string, display bool) string {
	t.Helper()
	out, err := Render(tex, display)
	if err != nil {
		t.Fatalf("Render(%q) failed: %v", tex, err)
	}
	return out
}

func TestBasics(t *testing.T) {
	cases := []struct {
		tex  string
		want []string
	}{
		{`x`, []string{`<mi>x</mi>`}},
		{`12`, []string{`<mn>12</mn>`}},
		{`a + b`, []string{`<mo>+</mo>`, `<mi>a</mi>`, `<mi>b</mi>`}},
		{`\alpha`, []string{`<mi>α</mi>`}},
		{`\pi`, []string{`<mi>π</mi>`}},
		{`\le`, []string{`<mo>≤</mo>`}},
		{`\frac{a}{b}`, []string{`<mfrac>`, `<mi>a</mi>`, `<mi>b</mi>`, `</mfrac>`}},
		{`\sqrt{x}`, []string{`<msqrt>`, `<mi>x</mi>`, `</msqrt>`}},
		{`\sqrt[3]{x}`, []string{`<mroot>`, `<mn>3</mn>`, `</mroot>`}},
		{`x^2`, []string{`<msup>`, `<mn>2</mn>`, `</msup>`}},
		{`x_i`, []string{`<msub>`}},
		{`a_i^2`, []string{`<msubsup>`}},
		{`\sum_{i=1}^{n} i`, []string{`<munderover>`, `<mo largeop="true" movablelimits="true">∑</mo>`, `<mn>1</mn>`, `<mi>n</mi>`}},
		{`\int_0^1 x\,dx`, []string{`<msubsup>`, `<mo largeop="true" movablelimits="true">∫</mo>`}},
		{`\lim_{x \to 0}`, []string{`<munder>`, `<mi>lim</mi>`, `<mo>→</mo>`}},
		{`\sin x`, []string{`<mi>sin</mi>`}},
		{`\mathbb{R}`, []string{`mathvariant="double-struck"`}},
		{`\text{if } x`, []string{`<mtext>if </mtext>`}},
		{`\left( \frac{a}{b} \right)`, []string{`fence="true"`, `<mfrac>`}},
		{`\vec{v}`, []string{`<mover accent="true">`, `<mo>→</mo>`}},
		{`\overline{AB}`, []string{`<mover accent="true">`}},
		{`\binom{n}{k}`, []string{`<mfrac>`, `fence="true"`}},
	}
	for _, c := range cases {
		out := render(t, c.tex, false)
		for _, want := range c.want {
			if !strings.Contains(out, want) {
				t.Errorf("Render(%q) is missing %q\n%s", c.tex, want, out)
			}
		}
		if !strings.HasPrefix(out, `<math`) || !strings.HasSuffix(out, `</math>`) {
			t.Errorf("Render(%q) is not a math element: %s", c.tex, out)
		}
	}
}

func TestDisplayMode(t *testing.T) {
	if !strings.Contains(render(t, `x`, true), `display="block"`) {
		t.Error("display math is not marked")
	}
	if !strings.Contains(render(t, `x`, false), `display="inline"`) {
		t.Error("inline math is not marked")
	}
}

func TestMatrices(t *testing.T) {
	out := render(t, `\begin{pmatrix} a & b \\ c & d \end{pmatrix}`, true)
	for _, want := range []string{`<mtable`, `<mtr>`, `<mtd>`, `<mi>d</mi>`, `fence="true"`} {
		if !strings.Contains(out, want) {
			t.Errorf("matrix is missing %q\n%s", want, out)
		}
	}
	if strings.Count(out, "<mtr>") != 2 {
		t.Errorf("matrix has %d rows", strings.Count(out, "<mtr>"))
	}
}

func TestCases(t *testing.T) {
	out := render(t, `\begin{cases} 1 & x > 0 \\ 0 & x \le 0 \end{cases}`, true)
	if !strings.Contains(out, `<mo fence="true" stretchy="true">{</mo>`) {
		t.Errorf("cases has no left brace:\n%s", out)
	}
	if !strings.Contains(out, "<mtable") {
		t.Errorf("cases is not a table:\n%s", out)
	}
}

func TestUnknownCommandsDegrade(t *testing.T) {
	out := render(t, `\notarealcommand{x}`, false)
	if !strings.Contains(out, "notarealcommand") {
		t.Errorf("an unknown command should still show:\n%s", out)
	}
}

func TestErrors(t *testing.T) {
	for _, tex := range []string{`\frac{a}`, `{`, `\left( x`} {
		if _, err := Render(tex, false); err == nil {
			t.Errorf("Render(%q) should fail", tex)
		}
	}
}

func TestSubscriptsDoNotEscape(t *testing.T) {
	out := render(t, `x^{a<b}`, false)
	if strings.Contains(out, "<b>") {
		t.Errorf("unescaped markup in output:\n%s", out)
	}
	if !strings.Contains(out, "&lt;") {
		t.Errorf("comparison not escaped:\n%s", out)
	}
}
