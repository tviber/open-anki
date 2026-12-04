package render

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type markdownPipeline struct {
	md goldmark.Markdown
}

func newMarkdownPipeline() *markdownPipeline {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM, extension.Typographer),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(util.Prioritized(mediaRewriter{}, 10)),
		),
		goldmark.WithRendererOptions(
			// A note may carry raw HTML: tables with classes, a <kbd>, a
			// video. Sanitize trims it to the whitelist afterwards.
			html.WithUnsafe(),
			html.WithXHTML(),
		),
	)
	md.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(&codeRenderer{}, 100),
	))
	return &markdownPipeline{md: md}
}

// render converts a note's Markdown into HTML, resolving math and audio.
func (p *markdownPipeline) render(src string) string {
	src, spans := extractMath(src)
	src = rewriteAudio(src)
	src = rewriteJapanese(src)

	var buf bytes.Buffer
	if err := p.md.Convert([]byte(src), &buf); err != nil {
		return "<p>" + escapeHTML(src) + "</p>"
	}
	out := buf.String()
	for i, s := range spans {
		token := fmt.Sprintf("<code>%s%d%s</code>", placeholderKey, i, placeholderKey)
		rendered := Math(s.tex, s.display)
		if !s.display {
			out = strings.Replace(out, token, rendered, 1)
			continue
		}
		// A display formula stands alone in its paragraph.
		block := `<div class="math-block">` + rendered + `</div>`
		done := false
		for _, wrap := range []string{"<p>" + token + "</p>", token} {
			if strings.Contains(out, wrap) {
				out = strings.Replace(out, wrap, block, 1)
				done = true
				break
			}
		}
		if !done {
			out = strings.Replace(out, token, block, 1)
		}
	}
	return out
}

const placeholderKey = "MQZ"

// ---------------------------------------------------------------------------
// Math

type mathSpan struct {
	tex     string
	display bool
}

// extractMath replaces $…$, $$…$$, \(…\) and \[…\] in prose with placeholders,
// leaving fenced code blocks, indented code and inline code spans alone, so a
// shell script's $PATH survives.
func extractMath(src string) (string, []mathSpan) {
	var spans []mathSpan
	var out strings.Builder

	lines := strings.SplitAfter(src, "\n")
	fence := ""
	var prose strings.Builder
	flush := func() {
		if prose.Len() > 0 {
			out.WriteString(scanProse(prose.String(), &spans))
			prose.Reset()
		}
	}
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if fence == "" {
			if tok := fenceToken(trimmed); tok != "" {
				flush()
				fence = tok
				out.WriteString(line)
				continue
			}
			if isIndentedCode(line) {
				flush()
				out.WriteString(line)
				continue
			}
			prose.WriteString(line)
			continue
		}
		out.WriteString(line)
		if strings.HasPrefix(trimmed, fence) {
			fence = ""
		}
	}
	flush()
	return out.String(), spans
}

func fenceToken(trimmed string) string {
	for _, tok := range []string{"```", "~~~"} {
		if strings.HasPrefix(trimmed, tok) {
			return tok
		}
	}
	return ""
}

func isIndentedCode(line string) bool {
	return strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")
}

// scanProse replaces math in a run of prose lines. Inline math stays on its
// line; display math may span several.
func scanProse(s string, spans *[]mathSpan) string {
	var b strings.Builder
	i := 0
	lineEnd := func(from int) int {
		if n := strings.IndexByte(s[from:], '\n'); n >= 0 {
			return from + n
		}
		return len(s)
	}
	for i < len(s) {
		c := s[i]
		switch {
		case c == '`':
			n := 1
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			closeTok := strings.Repeat("`", n)
			if end := strings.Index(s[i+n:lineEnd(i)], closeTok); end >= 0 {
				b.WriteString(s[i : i+n+end+n])
				i += n + end + n
				continue
			}
			b.WriteByte(c)
			i++
		case c == '\\' && i+1 < len(s) && s[i+1] == '$':
			b.WriteString(s[i : i+2])
			i += 2
		case c == '\\' && i+1 < len(s) && s[i+1] == '(':
			if end := strings.Index(s[i+2:lineEnd(i)], `\)`); end >= 0 {
				tex := s[i+2 : i+2+end]
				if strings.TrimSpace(tex) != "" {
					b.WriteString(placeholder(len(*spans)))
					*spans = append(*spans, mathSpan{tex: tex})
					i += 2 + end + 2
					continue
				}
			}
			b.WriteByte(c)
			i++
		case c == '\\' && i+1 < len(s) && s[i+1] == '[':
			if end := strings.Index(s[i+2:], `\]`); end >= 0 {
				tex := s[i+2 : i+2+end]
				if strings.TrimSpace(tex) != "" {
					b.WriteString(placeholder(len(*spans)))
					*spans = append(*spans, mathSpan{tex: tex, display: true})
					i += 2 + end + 2
					continue
				}
			}
			b.WriteByte(c)
			i++
		case c == '$' && i+1 < len(s) && s[i+1] == '$':
			if end := strings.Index(s[i+2:], "$$"); end >= 0 {
				tex := s[i+2 : i+2+end]
				if strings.TrimSpace(tex) != "" {
					b.WriteString(placeholder(len(*spans)))
					*spans = append(*spans, mathSpan{tex: tex, display: true})
					i += 2 + end + 2
					continue
				}
			}
			b.WriteString("$$")
			i += 2
		case c == '$' && i+1 < len(s) && s[i+1] != ' ' && s[i+1] != '\t' && s[i+1] != '\n':
			// A single $ opens math only when followed by a non-space, and
			// closes at a $ that follows one: "$5 and $6" stays money.
			if end := findCloseDollar(s[i+1 : lineEnd(i)]); end > 0 {
				tex := s[i+1 : i+1+end]
				if strings.TrimSpace(tex) != "" {
					b.WriteString(placeholder(len(*spans)))
					*spans = append(*spans, mathSpan{tex: tex})
					i += 1 + end + 1
					continue
				}
			}
			b.WriteByte(c)
			i++
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

func findCloseDollar(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == '$' && i > 0 && s[i-1] != ' ' && s[i-1] != '\t' {
			return i
		}
	}
	return -1
}

func placeholder(i int) string {
	return fmt.Sprintf("`%s%d%s`", placeholderKey, i, placeholderKey)
}

// ---------------------------------------------------------------------------
// Audio

// rewriteAudio turns [sound:file.wav] and {{audio:file.wav}} into a button the
// page wires to Go's audio player. Go plays the sound rather than the page,
// because WebKitGTK cannot stream media from a custom scheme.
func rewriteAudio(src string) string {
	// Count first, so that a card with several sounds numbers them instead of
	// showing identical buttons.
	total := 0
	for _, pair := range [][2]string{{"[sound:", "]"}, {"{{audio:", "}}"}} {
		total += strings.Count(src, pair[0])
	}
	index := 0
	for _, pair := range [][2]string{{"[sound:", "]"}, {"{{audio:", "}}"}} {
		for {
			start := strings.Index(src, pair[0])
			if start < 0 {
				break
			}
			rest := src[start+len(pair[0]):]
			end := strings.Index(rest, pair[1])
			if end < 0 {
				break
			}
			name := strings.TrimSpace(rest[:end])
			index++
			src = src[:start] + audioButton(name, index, total) + rest[end+len(pair[1]):]
		}
	}
	return src
}

func audioButton(name string, index, total int) string {
	label := "播放音频"
	if total > 1 {
		label = fmt.Sprintf("音频 %d", index)
	}
	return fmt.Sprintf(
		`<button class="audio" data-src="media/%s" title="%s" aria-label="播放音频">`+
			`<span class="audio-icon" aria-hidden="true"></span>`+
			`<span class="audio-label">%s</span></button>`,
		escapeAttr(name), escapeAttr(name), escapeHTML(label))
}

func fileExt(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i:]
	}
	return ""
}

// ---------------------------------------------------------------------------
// Images

type mediaRewriter struct{}

func (mediaRewriter) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		img, ok := n.(*ast.Image)
		if !ok {
			return ast.WalkContinue, nil
		}
		dest := string(img.Destination)
		if dest == "" || strings.Contains(dest, "://") || strings.HasPrefix(dest, "data:") {
			return ast.WalkContinue, nil
		}
		img.Destination = []byte("media/" + strings.TrimPrefix(dest, "./"))
		return ast.WalkContinue, nil
	})
}

// ---------------------------------------------------------------------------
// Code

type codeRenderer struct{}

func (r *codeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.renderFenced)
	reg.Register(ast.KindCodeBlock, r.renderBlock)
}

func (r *codeRenderer) renderFenced(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.FencedCodeBlock)
	var b strings.Builder
	for i := 0; i < n.Lines().Len(); i++ {
		seg := n.Lines().At(i)
		b.Write(seg.Value(source))
	}
	lang := ""
	if l := n.Language(source); l != nil {
		lang = string(l)
	}
	writeCode(w, b.String(), lang)
	return ast.WalkSkipChildren, nil
}

func (r *codeRenderer) renderBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.CodeBlock)
	var b strings.Builder
	for i := 0; i < n.Lines().Len(); i++ {
		seg := n.Lines().At(i)
		b.Write(seg.Value(source))
	}
	writeCode(w, b.String(), "")
	return ast.WalkSkipChildren, nil
}

func writeCode(w util.BufWriter, code, lang string) {
	lexer := pickLexer(lang, code)
	if lexer == nil {
		w.WriteString(`<pre class="chroma"><code>`)
		w.WriteString(escapeHTML(strings.TrimRight(code, "\n")))
		w.WriteString("</code></pre>\n")
		return
	}
	iterator, err := lexer.Tokenise(nil, code)
	if err != nil {
		w.WriteString(`<pre class="chroma"><code>`)
		w.WriteString(escapeHTML(strings.TrimRight(code, "\n")))
		w.WriteString("</code></pre>\n")
		return
	}
	formatter := chromahtml.New(chromahtml.WithClasses(true))
	var buf bytes.Buffer
	if err := formatter.Format(&buf, styles.Fallback, iterator); err != nil {
		w.WriteString(`<pre class="chroma"><code>`)
		w.WriteString(escapeHTML(strings.TrimRight(code, "\n")))
		w.WriteString("</code></pre>\n")
		return
	}
	w.WriteString(buf.String())
}

func pickLexer(lang, code string) chroma.Lexer {
	lang = strings.ToLower(strings.TrimSpace(lang))
	aliases := map[string]string{
		"js": "javascript", "ts": "typescript", "tsx": "typescript", "golang": "go",
		"py": "python", "rb": "ruby", "sh": "bash", "shell": "bash", "zsh": "bash",
		"yml": "yaml", "md": "markdown", "rs": "rust", "html": "html", "c++": "cpp",
		"c#": "csharp", "cs": "csharp", "kt": "kotlin", "objc": "objective-c",
	}
	if alias, ok := aliases[lang]; ok {
		lang = alias
	}
	if lang != "" {
		if l := lexers.Get(lang); l != nil {
			return chroma.Coalesce(l)
		}
	}
	if l := lexers.Analyse(code); l != nil {
		return chroma.Coalesce(l)
	}
	return nil
}
