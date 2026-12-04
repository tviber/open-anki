// Package mathml converts a practical subset of LaTeX math to MathML, which
// every web engine MyGo ships on renders natively. No JavaScript, no web font
// and no network are involved, so a card shows its formulas offline and at the
// size of the surrounding text.
package mathml

import (
	"errors"
	"fmt"
	"html"
	"strconv"
	"strings"
)

// Render returns the MathML markup for a LaTeX math expression. display asks
// for the block style, where fractions set larger and limits sit above and
// below their operator.
func Render(tex string, display bool) (string, error) {
	toks, err := lex(tex)
	if err != nil {
		return "", err
	}
	p := &parser{toks: toks}
	root, err := p.parseRow("")
	if err != nil {
		return "", err
	}
	if t := p.peek(); t.kind != tEOF {
		return "", fmt.Errorf("mathml: unexpected %q", t.text)
	}
	var b strings.Builder
	b.WriteString(`<math xmlns="http://www.w3.org/1998/Math/MathML"`)
	if display {
		b.WriteString(` display="block"`)
	} else {
		b.WriteString(` display="inline"`)
	}
	b.WriteString(`>`)
	write(&b, root, styleCtx{})
	b.WriteString(`</math>`)
	return b.String(), nil
}

// ---------------------------------------------------------------------------
// Lexer

type kind int

const (
	tEOF kind = iota
	tChar
	tCmd
	tNumber
	tLBrace
	tRBrace
	tSup
	tSub
	tAmp
	tNewline
	tSpace
)

type token struct {
	kind kind
	text string
}

func lex(s string) ([]token, error) {
	var out []token
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			j := i
			for j < len(runes) && (runes[j] == ' ' || runes[j] == '\t' || runes[j] == '\n' || runes[j] == '\r') {
				j++
			}
			out = append(out, token{tSpace, " "})
			i = j - 1
		case c == '%':
			for i < len(runes) && runes[i] != '\n' {
				i++
			}
			continue
		case c == '\\':
			if i+1 >= len(runes) {
				return nil, errors.New("mathml: trailing backslash")
			}
			n := runes[i+1]
			if n == '\\' {
				out = append(out, token{tNewline, `\\`})
				i++
				continue
			}
			if isLetter(n) {
				j := i + 1
				for j < len(runes) && isLetter(runes[j]) {
					j++
				}
				out = append(out, token{tCmd, string(runes[i+1 : j])})
				i = j - 1
				continue
			}
			out = append(out, token{tCmd, string(n)})
			i++
		case c == '{':
			out = append(out, token{tLBrace, "{"})
		case c == '}':
			out = append(out, token{tRBrace, "}"})
		case c == '^':
			out = append(out, token{tSup, "^"})
		case c == '_':
			out = append(out, token{tSub, "_"})
		case c == '&':
			out = append(out, token{tAmp, "&"})
		case c >= '0' && c <= '9':
			j := i
			for j < len(runes) && (runes[j] >= '0' && runes[j] <= '9' || runes[j] == '.') {
				j++
			}
			out = append(out, token{tNumber, string(runes[i:j])})
			i = j - 1
		default:
			out = append(out, token{tChar, string(c)})
		}
	}
	out = append(out, token{tEOF, ""})
	return out, nil
}

func isLetter(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

// ---------------------------------------------------------------------------
// Nodes

type node interface{}

type rowNode struct{ items []node }
type identNode struct{ s string }
type numNode struct{ s string }
type opNode struct {
	s      string
	large  bool
	limits bool
	// fn marks a function name such as sin or lim, which sets upright
	// rather than as an operator.
	fn bool
}
type textNode struct{ s string }
type fracNode struct{ num, den node }
type sqrtNode struct{ index, body node }
type scriptNode struct {
	base        node
	sub, sup    node
	under, over node
}
type styleNode struct {
	variant string
	body    node
}
type accentNode struct {
	chr   string
	body  node
	under bool
}
type fenceNode struct {
	open, close string
	body        node
}
type spaceNode struct{ em float64 }
type tableNode struct {
	rows  [][]node
	align []string
}

// ---------------------------------------------------------------------------
// Parser

type parser struct {
	toks []token
	pos  int
}

func (p *parser) peek() token { return p.toks[p.pos] }

func (p *parser) next() token {
	t := p.toks[p.pos]
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}

// parseRow reads atoms until the terminator named by end ("}" or "\right" or
// "\end", "&" and "\\" for table cells).
func (p *parser) parseRow(end string) (node, error) {
	var items []node
	for {
		t := p.peek()
		if t.kind == tEOF {
			break
		}
		if t.kind == tSpace {
			p.next()
			continue
		}
		if end == "}" && t.kind == tRBrace {
			break
		}
		if end == "]" && t.kind == tChar && t.text == "]" {
			break
		}
		if t.kind == tCmd && (t.text == "right" || t.text == "end") {
			break
		}
		if (end == "&" || end == "\\\\") && (t.kind == tAmp || t.kind == tNewline) {
			break
		}
		if t.kind == tRBrace {
			return nil, errors.New("mathml: unexpected }")
		}
		n, err := p.parseScripted()
		if err != nil {
			return nil, err
		}
		items = append(items, n)
	}
	if (end == "}" || end == "]") && p.peek().kind == tEOF {
		return nil, errors.New("mathml: unterminated group")
	}
	if len(items) == 1 {
		return items[0], nil
	}
	return rowNode{items}, nil
}

func (p *parser) parseScripted() (node, error) {
	base, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	var sub, sup, under, over node
	for {
		for p.peek().kind == tSpace {
			p.next()
		}
		t := p.peek()
		switch {
		case t.kind == tSup:
			p.next()
			arg, err := p.parseAtom()
			if err != nil {
				return nil, err
			}
			if sup != nil {
				return nil, errors.New("mathml: double superscript")
			}
			sup = arg
		case t.kind == tSub:
			p.next()
			arg, err := p.parseAtom()
			if err != nil {
				return nil, err
			}
			if sub != nil {
				return nil, errors.New("mathml: double subscript")
			}
			sub = arg
		case t.kind == tChar && t.text == "'":
			p.next()
			prime := opNode{s: "′"}
			if sup == nil {
				sup = prime
			} else {
				sup = rowNode{[]node{sup, prime}}
			}
		default:
			if sub == nil && sup == nil {
				return base, nil
			}
			sn := scriptNode{base: base, sub: sub, sup: sup, under: under, over: over}
			if op, ok := base.(opNode); ok && op.limits {
				sn.under, sn.over = sub, sup
				sn.sub, sn.sup = nil, nil
			}
			return sn, nil
		}
	}
}

func (p *parser) parseAtom() (node, error) {
	t := p.next()
	switch t.kind {
	case tLBrace:
		n, err := p.parseRow("}")
		if err != nil {
			return nil, err
		}
		if p.peek().kind == tRBrace {
			p.next()
		}
		return n, nil
	case tNumber:
		return numNode{t.text}, nil
	case tCmd:
		return p.parseCommand(t.text)
	case tChar:
		return charNode(t.text), nil
	case tEOF:
		return rowNode{}, nil
	}
	return nil, fmt.Errorf("mathml: unexpected %q", t.text)
}

func (p *parser) group() (node, error) {
	if p.peek().kind == tEOF {
		return nil, errors.New("mathml: missing argument")
	}
	if p.peek().kind != tLBrace {
		// TeX allows a single token as an argument.
		return p.parseAtom()
	}
	p.next()
	n, err := p.parseRow("}")
	if err != nil {
		return nil, err
	}
	if p.peek().kind == tRBrace {
		p.next()
	}
	return n, nil
}

func (p *parser) groupText() (string, error) {
	if p.peek().kind != tLBrace {
		t := p.next()
		return t.text, nil
	}
	depth := 1
	p.next()
	var b strings.Builder
	for depth > 0 {
		t := p.next()
		switch t.kind {
		case tEOF:
			return "", errors.New("mathml: unterminated group")
		case tLBrace:
			depth++
			b.WriteString("{")
		case tRBrace:
			depth--
			if depth > 0 {
				b.WriteString("}")
			}
		case tNewline:
			b.WriteString(" ")
		case tSpace:
			b.WriteString(" ")
		default:
			if t.kind == tCmd && len(t.text) == 1 {
				b.WriteString(t.text)
				continue
			}
			b.WriteString(t.text)
		}
	}
	return b.String(), nil
}

func (p *parser) parseCommand(name string) (node, error) {
	switch name {
	case "frac", "dfrac", "tfrac", "cfrac":
		num, err := p.group()
		if err != nil {
			return nil, err
		}
		den, err := p.group()
		if err != nil {
			return nil, err
		}
		return fracNode{num, den}, nil
	case "binom", "dbinom", "tbinom":
		num, err := p.group()
		if err != nil {
			return nil, err
		}
		den, err := p.group()
		if err != nil {
			return nil, err
		}
		return fenceNode{open: "(", close: ")", body: fracNode{num, den}}, nil
	case "sqrt":
		var index node
		if p.peek().kind == tChar && p.peek().text == "[" {
			p.next()
			n, err := p.parseRow("]")
			if err != nil {
				return nil, err
			}
			if p.peek().kind == tChar && p.peek().text == "]" {
				p.next()
			}
			index = n
		}
		body, err := p.group()
		if err != nil {
			return nil, err
		}
		return sqrtNode{index: index, body: body}, nil
	case "text", "textrm", "textnormal", "mbox", "textit", "textbf":
		s, err := p.groupText()
		if err != nil {
			return nil, err
		}
		return styleNode{variant: textVariant(name), body: textNode{s}}, nil
	case "mathrm", "operatorname", "mathsf", "mathtt", "mathbf", "mathit", "mathbb", "mathcal", "mathfrak", "boldsymbol":
		body, err := p.group()
		if err != nil {
			return nil, err
		}
		return styleNode{variant: commandVariant(name), body: body}, nil
	case "overline", "bar":
		body, err := p.group()
		if err != nil {
			return nil, err
		}
		return accentNode{chr: "¯", body: body}, nil
	case "underline":
		body, err := p.group()
		if err != nil {
			return nil, err
		}
		return accentNode{chr: "_", body: body, under: true}, nil
	case "vec":
		body, err := p.group()
		if err != nil {
			return nil, err
		}
		return accentNode{chr: "→", body: body}, nil
	case "hat", "widehat":
		body, err := p.group()
		if err != nil {
			return nil, err
		}
		return accentNode{chr: "^", body: body}, nil
	case "tilde", "widetilde":
		body, err := p.group()
		if err != nil {
			return nil, err
		}
		return accentNode{chr: "~", body: body}, nil
	case "dot":
		body, err := p.group()
		if err != nil {
			return nil, err
		}
		return accentNode{chr: "˙", body: body}, nil
	case "ddot":
		body, err := p.group()
		if err != nil {
			return nil, err
		}
		return accentNode{chr: "¨", body: body}, nil
	case "left":
		return p.parseLeft()
	case "right":
		return nil, errors.New("mathml: \\right without \\left")
	case "begin":
		return p.parseEnv()
	case "end":
		return nil, errors.New("mathml: \\end without \\begin")
	case "displaystyle", "textstyle", "scriptstyle", "limits", "nolimits", "nonumber", "notag":
		return rowNode{}, nil
	case ",", ";", ":", " ":
		return spaceNode{em: 0.1667}, nil
	case "quad":
		return spaceNode{em: 1}, nil
	case "qquad":
		return spaceNode{em: 2}, nil
	case "!":
		return spaceNode{em: -0.1667}, nil
	}
	if s, ok := symbols[name]; ok {
		return s, nil
	}
	if f, ok := functions[name]; ok {
		return opNode{s: f, limits: limitFunctions[name], fn: true}, nil
	}
	// Unknown commands show their name rather than failing the whole formula.
	return textNode{"\\" + name}, nil
}

func (p *parser) parseLeft() (node, error) {
	open, err := p.delimiter()
	if err != nil {
		return nil, err
	}
	body, err := p.parseRow("\\right")
	if err != nil {
		return nil, err
	}
	if p.peek().kind == tCmd && p.peek().text == "right" {
		p.next()
	}
	close, err := p.delimiter()
	if err != nil {
		return nil, err
	}
	return fenceNode{open: open, close: close, body: body}, nil
}

func (p *parser) delimiter() (string, error) {
	t := p.next()
	switch t.kind {
	case tChar:
		if t.text == "." {
			return "", nil
		}
		return t.text, nil
	case tCmd:
		if s, ok := delimiters[t.text]; ok {
			return s, nil
		}
		return t.text, nil
	}
	return "", fmt.Errorf("mathml: expected a delimiter, got %q", t.text)
}

func (p *parser) parseEnv() (node, error) {
	name, err := p.groupText()
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	var rows [][]node
	var cells []node
	for {
		cell, err := p.parseRow("&")
		if err != nil {
			return nil, err
		}
		cells = append(cells, cell)
		t := p.peek()
		if t.kind == tAmp {
			p.next()
			continue
		}
		if t.kind == tNewline {
			p.next()
			// A trailing \\ before \end leaves an empty row.
			if p.peek().kind == tCmd && p.peek().text == "end" {
				rows = append(rows, cells)
				cells = nil
				break
			}
			rows = append(rows, cells)
			cells = nil
			continue
		}
		rows = append(rows, cells)
		break
	}
	if p.peek().kind == tCmd && p.peek().text == "end" {
		p.next()
		if _, err := p.groupText(); err != nil {
			return nil, err
		}
	}
	if len(rows) == 0 || (len(rows) == 1 && len(rows[0]) == 1) {
		if len(rows) == 1 && len(rows[0]) == 1 {
			if r, ok := rows[0][0].(rowNode); ok && len(r.items) == 0 {
				return tableNode{rows: rows}, nil
			}
		}
	}
	t := tableNode{rows: rows}
	switch name {
	case "pmatrix":
		return fenceNode{open: "(", close: ")", body: t}, nil
	case "bmatrix":
		return fenceNode{open: "[", close: "]", body: t}, nil
	case "vmatrix":
		return fenceNode{open: "|", close: "|", body: t}, nil
	case "Vmatrix":
		return fenceNode{open: "‖", close: "‖", body: t}, nil
	case "cases", "dcases":
		return fenceNode{open: "{", close: "", body: t}, nil
	case "aligned", "align", "align*", "split", "gathered", "array":
		t.align = []string{"left"}
		return t, nil
	}
	return t, nil
}

// ---------------------------------------------------------------------------
// Symbols

func charNode(s string) node {
	switch s {
	case "(", ")", "[", "]", "|":
		return opNode{s: s}
	case "+", "-", "=", "<", ">", "/", "*", "!", ",", ";", ":", ".", "?", "'":
		return opNode{s: s}
	}
	if isLetter([]rune(s)[0]) {
		return identNode{s}
	}
	return opNode{s: s}
}

var delimiters = map[string]string{
	"lbrace": "{", "rbrace": "}", "lvert": "|", "rvert": "|", "vert": "|",
	"langle": "⟨", "rangle": "⟩", "lfloor": "⌊", "rfloor": "⌋",
	"lceil": "⌈", "rceil": "⌉", "lVert": "‖", "rVert": "‖", "|": "‖",
}

var functions = map[string]string{
	"sin": "sin", "cos": "cos", "tan": "tan", "cot": "cot", "sec": "sec", "csc": "csc",
	"arcsin": "arcsin", "arccos": "arccos", "arctan": "arctan",
	"sinh": "sinh", "cosh": "cosh", "tanh": "tanh",
	"log": "log", "ln": "ln", "lg": "lg", "exp": "exp",
	"lim": "lim", "max": "max", "min": "min", "sup": "sup", "inf": "inf",
	"det": "det", "dim": "dim", "gcd": "gcd", "deg": "deg", "arg": "arg", "ker": "ker",
	"Pr": "Pr",
}

var limitFunctions = map[string]bool{"lim": true, "max": true, "min": true, "sup": true, "inf": true, "det": true, "gcd": true, "Pr": true}

var symbols = map[string]node{
	// Greek
	"alpha": identNode{"α"}, "beta": identNode{"β"}, "gamma": identNode{"γ"},
	"delta": identNode{"δ"}, "epsilon": identNode{"ϵ"}, "varepsilon": identNode{"ε"},
	"zeta": identNode{"ζ"}, "eta": identNode{"η"}, "theta": identNode{"θ"},
	"vartheta": identNode{"ϑ"}, "iota": identNode{"ι"}, "kappa": identNode{"κ"},
	"lambda": identNode{"λ"}, "mu": identNode{"μ"}, "nu": identNode{"ν"},
	"xi": identNode{"ξ"}, "pi": identNode{"π"}, "varpi": identNode{"ϖ"},
	"rho": identNode{"ρ"}, "varrho": identNode{"ϱ"}, "sigma": identNode{"σ"},
	"varsigma": identNode{"ς"}, "tau": identNode{"τ"}, "upsilon": identNode{"υ"},
	"phi": identNode{"ϕ"}, "varphi": identNode{"φ"}, "chi": identNode{"χ"},
	"psi": identNode{"ψ"}, "omega": identNode{"ω"},
	"Gamma": identNode{"Γ"}, "Delta": identNode{"Δ"}, "Theta": identNode{"Θ"},
	"Lambda": identNode{"Λ"}, "Xi": identNode{"Ξ"}, "Pi": identNode{"Π"},
	"Sigma": identNode{"Σ"}, "Upsilon": identNode{"Υ"}, "Phi": identNode{"Φ"},
	"Psi": identNode{"Ψ"}, "Omega": identNode{"Ω"},

	// Operators and relations
	"pm": opNode{s: "±"}, "mp": opNode{s: "∓"}, "times": opNode{s: "×"},
	"div": opNode{s: "÷"}, "cdot": opNode{s: "⋅"}, "ast": opNode{s: "∗"},
	"star": opNode{s: "⋆"}, "circ": opNode{s: "∘"}, "bullet": opNode{s: "∙"},
	"le": opNode{s: "≤"}, "leq": opNode{s: "≤"}, "ge": opNode{s: "≥"},
	"geq": opNode{s: "≥"}, "ne": opNode{s: "≠"}, "neq": opNode{s: "≠"},
	"approx": opNode{s: "≈"}, "equiv": opNode{s: "≡"}, "cong": opNode{s: "≅"},
	"sim": opNode{s: "∼"}, "simeq": opNode{s: "≃"}, "propto": opNode{s: "∝"},
	"ll": opNode{s: "≪"}, "gg": opNode{s: "≫"},
	"in": opNode{s: "∈"}, "notin": opNode{s: "∉"}, "ni": opNode{s: "∋"},
	"subset": opNode{s: "⊂"}, "supset": opNode{s: "⊃"},
	"subseteq": opNode{s: "⊆"}, "supseteq": opNode{s: "⊇"},
	"cup": opNode{s: "∪"}, "cap": opNode{s: "∩"}, "setminus": opNode{s: "∖"},
	"emptyset": opNode{s: "∅"}, "varnothing": opNode{s: "∅"},
	"forall": opNode{s: "∀"}, "exists": opNode{s: "∃"}, "nexists": opNode{s: "∄"},
	"neg": opNode{s: "¬"}, "lnot": opNode{s: "¬"}, "land": opNode{s: "∧"},
	"wedge": opNode{s: "∧"}, "lor": opNode{s: "∨"}, "vee": opNode{s: "∨"},
	"to": opNode{s: "→"}, "rightarrow": opNode{s: "→"}, "leftarrow": opNode{s: "←"},
	"Rightarrow": opNode{s: "⇒"}, "Leftarrow": opNode{s: "⇐"},
	"Leftrightarrow": opNode{s: "⇔"}, "leftrightarrow": opNode{s: "↔"},
	"mapsto": opNode{s: "↦"}, "implies": opNode{s: "⟹"}, "iff": opNode{s: "⟺"},
	"uparrow": opNode{s: "↑"}, "downarrow": opNode{s: "↓"},
	"infty": opNode{s: "∞"}, "partial": opNode{s: "∂"}, "nabla": opNode{s: "∇"},
	"angle": opNode{s: "∠"}, "perp": opNode{s: "⊥"}, "parallel": opNode{s: "∥"},
	"degree": opNode{s: "°"}, "prime": opNode{s: "′"},
	"ldots": opNode{s: "…"}, "cdots": opNode{s: "⋯"}, "dots": opNode{s: "…"},
	"vdots": opNode{s: "⋮"}, "ddots": opNode{s: "⋱"},
	"ell": identNode{"ℓ"}, "hbar": identNode{"ℏ"}, "Re": identNode{"ℜ"}, "Im": identNode{"ℑ"},
	"aleph": identNode{"ℵ"}, "therefore": opNode{s: "∴"}, "because": opNode{s: "∵"},
	"langle": opNode{s: "⟨"}, "rangle": opNode{s: "⟩"},
	"lbrace": opNode{s: "{"}, "rbrace": opNode{s: "}"},
	"lceil": opNode{s: "⌈"}, "rceil": opNode{s: "⌉"},
	"lfloor": opNode{s: "⌊"}, "rfloor": opNode{s: "⌋"},
	"vert": opNode{s: "|"}, "Vert": opNode{s: "‖"}, "|": opNode{s: "‖"},
	"{": opNode{s: "{"}, "}": opNode{s: "}"}, "%": opNode{s: "%"},
	"#": opNode{s: "#"}, "&": opNode{s: "&"}, "_": opNode{s: "_"},

	// Large operators
	"sum":      opNode{s: "∑", large: true, limits: true},
	"prod":     opNode{s: "∏", large: true, limits: true},
	"coprod":   opNode{s: "∐", large: true, limits: true},
	"int":      opNode{s: "∫", large: true},
	"iint":     opNode{s: "∬", large: true},
	"iiint":    opNode{s: "∭", large: true},
	"oint":     opNode{s: "∮", large: true},
	"bigcup":   opNode{s: "⋃", large: true, limits: true},
	"bigcap":   opNode{s: "⋂", large: true, limits: true},
	"bigoplus": opNode{s: "⨁", large: true, limits: true},
}

func commandVariant(name string) string {
	switch name {
	case "mathrm", "operatorname":
		return "normal"
	case "mathsf":
		return "sans-serif"
	case "mathtt":
		return "monospace"
	case "mathbf", "boldsymbol":
		return "bold"
	case "mathit":
		return "italic"
	case "mathbb":
		return "double-struck"
	case "mathcal":
		return "script"
	case "mathfrak":
		return "fraktur"
	}
	return ""
}

func textVariant(name string) string {
	switch name {
	case "textit":
		return "italic"
	case "textbf":
		return "bold"
	}
	return "normal"
}

// ---------------------------------------------------------------------------
// Writer

type styleCtx struct {
	variant string
}

func write(b *strings.Builder, n node, sc styleCtx) {
	switch v := n.(type) {
	case nil:
		return
	case rowNode:
		if len(v.items) == 0 {
			return
		}
		b.WriteString("<mrow>")
		for _, it := range v.items {
			write(b, it, sc)
		}
		b.WriteString("</mrow>")
	case identNode:
		b.WriteString("<mi")
		if sc.variant != "" {
			b.WriteString(` mathvariant="` + sc.variant + `"`)
		}
		b.WriteString(">")
		b.WriteString(esc(v.s))
		b.WriteString("</mi>")
	case numNode:
		b.WriteString("<mn>")
		b.WriteString(esc(v.s))
		b.WriteString("</mn>")
	case opNode:
		if v.fn {
			b.WriteString("<mi>" + esc(v.s) + "</mi>")
			break
		}
		if v.large {
			b.WriteString(`<mo largeop="true" movablelimits="true">`)
		} else {
			b.WriteString("<mo>")
		}
		b.WriteString(esc(v.s))
		b.WriteString("</mo>")
	case textNode:
		b.WriteString("<mtext>")
		b.WriteString(esc(v.s))
		b.WriteString("</mtext>")
	case styleNode:
		inner := sc
		inner.variant = v.variant
		write(b, wrap(v.body), inner)
	case fracNode:
		b.WriteString("<mfrac>")
		write(b, v.num, sc)
		write(b, v.den, sc)
		b.WriteString("</mfrac>")
	case sqrtNode:
		if v.index == nil {
			b.WriteString("<msqrt>")
			write(b, v.body, sc)
			b.WriteString("</msqrt>")
			return
		}
		b.WriteString("<mroot>")
		write(b, v.body, sc)
		write(b, v.index, sc)
		b.WriteString("</mroot>")
	case scriptNode:
		base := wrap(v.base)
		switch {
		case v.under != nil && v.over != nil:
			b.WriteString("<munderover>")
			write(b, base, sc)
			write(b, v.under, sc)
			write(b, v.over, sc)
			b.WriteString("</munderover>")
		case v.under != nil:
			b.WriteString("<munder>")
			write(b, base, sc)
			write(b, v.under, sc)
			b.WriteString("</munder>")
		case v.over != nil:
			b.WriteString("<mover>")
			write(b, base, sc)
			write(b, v.over, sc)
			b.WriteString("</mover>")
		case v.sub != nil && v.sup != nil:
			b.WriteString("<msubsup>")
			write(b, base, sc)
			write(b, v.sub, sc)
			write(b, v.sup, sc)
			b.WriteString("</msubsup>")
		case v.sub != nil:
			b.WriteString("<msub>")
			write(b, base, sc)
			write(b, v.sub, sc)
			b.WriteString("</msub>")
		default:
			b.WriteString("<msup>")
			write(b, base, sc)
			write(b, v.sup, sc)
			b.WriteString("</msup>")
		}
	case accentNode:
		if v.under {
			b.WriteString(`<munder accentunder="true">`)
		} else {
			b.WriteString(`<mover accent="true">`)
		}
		write(b, wrap(v.body), sc)
		b.WriteString("<mo>" + esc(v.chr) + "</mo>")
		if v.under {
			b.WriteString("</munder>")
		} else {
			b.WriteString("</mover>")
		}
	case fenceNode:
		b.WriteString("<mrow>")
		if v.open != "" {
			b.WriteString(`<mo fence="true" stretchy="true">` + esc(v.open) + `</mo>`)
		}
		write(b, wrap(v.body), sc)
		if v.close != "" {
			b.WriteString(`<mo fence="true" stretchy="true">` + esc(v.close) + `</mo>`)
		}
		b.WriteString("</mrow>")
	case spaceNode:
		b.WriteString(`<mspace width="` + strconv.FormatFloat(v.em, 'f', 3, 64) + `em"/>`)
	case tableNode:
		b.WriteString(`<mtable columnalign="center" rowspacing="0.4em">`)
		for _, row := range v.rows {
			b.WriteString("<mtr>")
			for _, cell := range row {
				b.WriteString("<mtd>")
				write(b, cell, sc)
				b.WriteString("</mtd>")
			}
			b.WriteString("</mtr>")
		}
		b.WriteString("</mtable>")
	default:
	}
}

// wrap makes a single node safe to place inside a script element, where a bare
// operator would otherwise attach to the wrong base.
func wrap(n node) node {
	switch v := n.(type) {
	case rowNode:
		if len(v.items) == 1 {
			return v
		}
		return v
	case opNode:
		return rowNode{[]node{v}}
	default:
		return n
	}
}

func esc(s string) string { return html.EscapeString(s) }
