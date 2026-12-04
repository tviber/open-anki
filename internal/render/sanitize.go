package render

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Sanitize keeps the HTML a card may show and drops the rest.
//
// Card content is partly written by the user and partly imported, and the page
// that shows it is an untrusted web view with no access to Go. Both layers
// matter: the web view cannot call anything, and this whitelist means it never
// runs a script, loads a frame or reaches the network.
func Sanitize(src string) string {
	ctx := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(src), ctx)
	if err != nil {
		return escapeHTML(src)
	}
	var b strings.Builder
	for _, n := range nodes {
		if kept := filter(n); len(kept) > 0 {
			for _, k := range kept {
				_ = html.Render(&b, k)
			}
		}
	}
	return b.String()
}

// dropped elements disappear with everything inside them.
var dropped = map[string]bool{
	"script": true, "style": true, "iframe": true, "object": true, "embed": true,
	"link": true, "meta": true, "base": true, "form": true, "input": true,
	"textarea": true, "select": true, "option": true,
	"frame": true, "frameset": true, "noscript": true, "template": true,
	"video": true, "audio": true, "source": true, "track": true, "svg": true,
}

// unwrapped elements keep their children but lose their own tag.
var unwrapped = map[string]bool{
	"html": true, "head": true, "body": true, "font": true, "center": true,
}

var allowed = map[string]bool{
	// Blocks and text.
	"p": true, "br": true, "hr": true, "div": true, "span": true, "blockquote": true,
	"pre": true, "code": true, "kbd": true, "samp": true, "var": true, "mark": true,
	"strong": true, "b": true, "em": true, "i": true, "u": true, "s": true,
	"del": true, "ins": true, "sub": true, "sup": true, "small": true, "abbr": true,
	"cite": true, "q": true, "dfn": true, "time": true, "address": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"ul": true, "ol": true, "li": true, "dl": true, "dt": true, "dd": true,
	"table": true, "thead": true, "tbody": true, "tfoot": true, "tr": true,
	"th": true, "td": true, "caption": true, "colgroup": true, "col": true,
	"figure": true, "figcaption": true, "details": true, "summary": true,
	"a": true, "img": true, "button": true, "picture": true,
	// Japanese readings: <ruby>漢字<rp>（</rp><rt>かんじ</rt><rp>）</rp></ruby>.
	"ruby": true, "rt": true, "rp": true,
}

var allowedAttrs = map[string]bool{
	"class": true, "id": true, "title": true, "lang": true, "dir": true,
	"href": true, "src": true, "alt": true, "width": true, "height": true,
	"align": true, "colspan": true, "rowspan": true, "span": true,
	"start": true, "reversed": true, "type": true, "value": true,
	"cite": true, "datetime": true, "abbr": true, "open": true,
	"role": true, "aria-label": true, "aria-hidden": true, "tabindex": true,
	"data-src": true, "loading": true,
}

// MathML attributes MathML Core understands.
var allowedMathAttrs = map[string]bool{
	"display": true, "mathvariant": true, "fence": true, "stretchy": true,
	"largeop": true, "movablelimits": true, "accent": true, "accentunder": true,
	"columnalign": true, "rowspacing": true, "columnspacing": true,
	"scriptlevel": true, "linethickness": true, "notation": true, "form": true,
	"symmetric": true, "separators": true, "open": true, "close": true,
	"minsize": true, "maxsize": true, "displaystyle": true, "xmlns": true,
}

var mathTags = map[string]bool{
	"math": true, "mrow": true, "mi": true, "mn": true, "mo": true, "mtext": true,
	"mspace": true, "mfrac": true, "msqrt": true, "mroot": true, "msup": true,
	"msub": true, "msubsup": true, "munder": true, "mover": true, "munderover": true,
	"mmultiscripts": true, "mprescripts": true, "mnone": true, "mtable": true,
	"mtr": true, "mtd": true, "mstyle": true, "merror": true, "mpadded": true,
	"mphantom": true, "menclose": true, "maction": true, "semantics": true,
	"annotation": true, "annotation-xml": true,
}

func filter(n *html.Node) []*html.Node {
	switch n.Type {
	case html.TextNode:
		c := &html.Node{Type: html.TextNode, Data: n.Data}
		return []*html.Node{c}
	case html.CommentNode, html.DoctypeNode:
		return nil
	case html.ElementNode:
		tag := strings.ToLower(n.Data)
		if dropped[tag] {
			return nil
		}
		isMath := mathTags[tag] || n.Namespace == "math"
		var kids []*html.Node
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			kids = append(kids, filter(c)...)
		}
		if unwrapped[tag] || (!allowed[tag] && !isMath) {
			return kids
		}
		out := &html.Node{
			Type:      html.ElementNode,
			Data:      tag,
			DataAtom:  n.DataAtom,
			Namespace: n.Namespace,
		}
		if isMath {
			out.Namespace = "math"
		}
		for _, a := range n.Attr {
			if !keepAttr(a, isMath) {
				continue
			}
			out.Attr = append(out.Attr, a)
		}
		for _, k := range kids {
			out.AppendChild(k)
		}
		return []*html.Node{out}
	}
	return nil
}

func keepAttr(a html.Attribute, isMath bool) bool {
	key := strings.ToLower(a.Key)
	if strings.HasPrefix(key, "on") || key == "style_unsafe" {
		return false
	}
	if isMath {
		return allowedMathAttrs[key] || allowedAttrs[key]
	}
	if !allowedAttrs[key] {
		return false
	}
	switch key {
	case "href":
		return safeURL(a.Val, false)
	case "src":
		return safeURL(a.Val, true)
	}
	return true
}

// safeURL allows links out to the web and images from the note's own media,
// nothing else: no javascript:, no data: HTML, no file paths.
func safeURL(v string, image bool) bool {
	s := strings.TrimSpace(strings.ToLower(v))
	switch {
	case strings.HasPrefix(s, "http://"), strings.HasPrefix(s, "https://"):
		return true
	case strings.HasPrefix(s, "mailto:"):
		return !image
	case strings.HasPrefix(s, "media/"):
		return true
	case strings.HasPrefix(s, "data:image/"):
		return image && (strings.Contains(s, "png;") || strings.Contains(s, "jpeg;") || strings.Contains(s, "jpg;") || strings.Contains(s, "gif;") || strings.Contains(s, "webp;") || strings.Contains(s, "svg+xml;"))
	case s == "" || strings.HasPrefix(s, "#"), strings.HasPrefix(s, "/"):
		return !image
	}
	return false
}

func escapeHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func escapeAttr(s string) string { return escapeHTML(s) }
