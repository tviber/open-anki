// Command cardpreview writes a static page of sample cards with the real card
// stylesheet, so the typography can be looked at in a browser.
package main

import (
	"fmt"
	"os"
	"strings"

	"openanki/internal/media"
	"openanki/internal/render"
)

func main() {
	raw, err := media.PageHTML()
	if err != nil {
		panic(err)
	}
	page := string(raw)
	start := strings.Index(page, "<style>")
	end := strings.Index(page, "</style>")
	if start < 0 || end < 0 {
		panic("no style block")
	}
	style := page[start+len("<style>") : end]

	r := render.New()
	samples := []struct {
		caption string
		note    render.Note
		side    render.Side
	}{
		{"基础问答 · 问题", render.Note{Model: render.Basic, Front: "为什么复习要**拉开间隔**，而不是一次看很多遍？"}, render.Question},
		{"基础问答 · 答案（含图片）", render.Note{Model: render.Basic, Front: "记忆如何衰减？", Back: "按幂律。\n\n![遗忘曲线](forgetting-curve.svg)\n\n在**快要忘记**的那一刻复习，加固得最多。"}, render.Answer},
		{"代码", render.Note{Model: render.Basic, Front: "这段 Go 会打印什么？\n\n```go\nfunc main() {\n\ts := []int{1, 2, 3}\n\tfor _, v := range s {\n\t\tdefer fmt.Print(v)\n\t}\n}\n```"}, render.Answer},
		{"数学", render.Note{Model: render.Basic, Front: "写出欧拉恒等式。", Back: "$$e^{i\\pi} + 1 = 0$$\n\n它把 $e$、$i$、$\\pi$、$1$、$0$ 连在一起。"}, render.Answer},
		{"挖空 · 答案", render.Note{Model: render.Cloze, Text: "地球是太阳系由内往外的第 {{c1::三}} 颗行星，也是目前唯一已知存在 {{c2::生命}} 的天体。", Ordinal: 2}, render.Answer},
		{"挖空 · 提示", render.Note{Model: render.Cloze, Text: "Go 的并发模型里，{{c1::goroutine}} 是极轻量的执行单元；它们通过 {{c2::channel::通信的管道}} 传递数据。", Ordinal: 2}, render.Question},
		{"表格与列表", render.Note{Model: render.Basic, Front: "复习时的键盘操作？", Back: "| 按键 | 动作 |\n| --- | --- |\n| `空格` | 翻面 |\n| `1`-`4` | 评分 |\n\n- 顺序：学习 → 到期 → 新卡\n- 评分会决定下次间隔"}, render.Answer},
		{"日语 · 注音与音调", render.Note{Model: render.Basic, Front: "学校[がっこう|0] に行きます。\n\n- 平板：がっこう[0]、ともだち[0]\n- 頭高：はし[1]、ほん[1]\n- 中高：たべる[2]、おおきい[3]\n- 尾高：やま[2]、おとこ[3]"}, render.Question},
		{"日语 · 词汇卡", render.Note{Model: render.Basic, Front: "食[た]べる 是什么意思？\n\n[sound:pitch-c5.wav]", Back: "**吃**。一段动词，音调 2：たべる[2]。\n\n> 昨日[きのう]、ラーメン[1]を食[た]べました。"}, render.Answer},
	}

	pick := map[int]bool{}
	for _, a := range os.Args[2:] {
		var n int
		fmt.Sscanf(a, "%d", &n)
		pick[n] = true
	}

	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html lang=\"zh-Hans\" data-theme=\"light\"><head><meta charset=\"utf-8\">")
	b.WriteString("<title>Cadence cards</title>")
	b.WriteString("<style>" + style + "</style>")
	b.WriteString("<style>" + r.HighlightCSS() + "</style>")
	b.WriteString(`<style>
	  html, body { overflow: auto; background: #f2f3f5; }
	  body { padding: 24px; }
	  .wrap { max-width: 860px; margin: 0 auto; display: grid; gap: 18px; }
	  .card { background: #fff; border: 1px solid #e6e8ec; border-radius: 14px; overflow: hidden; }
	  .cap { font: 500 11px ui-sans-serif, system-ui; color: #6b7280; padding: 10px 18px; border-bottom: 1px solid #eef0f3; background: #fafbfc; }
	  .stage { height: auto; padding: 22px 26px; }
	  .content { opacity: 1; transform: none; }
	</style></head><body><div class="wrap">`)
	for i, s := range samples {
		if len(pick) > 0 && !pick[i] {
			continue
		}
		b.WriteString("<section class=\"card\"><div class=\"cap\">" + s.caption + "</div>")
		b.WriteString("<div class=\"stage\"><div class=\"content\">" + r.Card(s.note, s.side) + "</div></div></section>")
	}
	b.WriteString("</div></body></html>")

	out := "cards-preview.html"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	if err := os.WriteFile(out, []byte(b.String()), 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote", out)
}
