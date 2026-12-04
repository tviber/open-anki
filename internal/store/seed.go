package store

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"openanki/internal/render"
)

// Seed fills an empty database with two decks that show what the app can do:
// Markdown, code, formulas, clozes, images and sound. It does nothing when the
// user already has decks.
func (db *DB) Seed(ctx context.Context, mediaDir string) error {
	existing, err := db.Decks(ctx)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	if err := writeSeedMedia(mediaDir); err != nil {
		return err
	}

	type note struct {
		path  string
		model render.Model
		front string
		back  string
		text  string
		extra string
		tags  []string
	}
	const code = "```"

	notes := []note{
		{
			path:  "示例 · 快速上手::基础",
			front: "**Cadence** 是用什么技术栈做出来的？",
			back: "纯 Go，无 cgo，两套渲染层各司其职：\n\n" +
				"- **界面骨架**（牌组树、浏览器、统计、设置）由 MyGo 直接画在 GPU 上，启动即用，不加载任何网页；\n" +
				"- **卡片正反面**交给系统 WebView，于是 Markdown、HTML/CSS、代码高亮、数学公式和 Cloze 都能原生呈现；\n" +
				"- **调度**用 FSRS 计算，放在后台 goroutine 里，界面永远不等它。",
			tags: []string{"介绍"},
		},
		{
			path:  "示例 · 快速上手::基础",
			front: "一天的复习里，卡片是怎么排序的？",
			back: "按**遗忘的紧迫程度**，而不是按创建时间：\n\n" +
				"1. 到期的新学卡（分钟级步骤，马上就要忘）；\n" +
				"2. 到期的复习卡，最该复习的排在前面；\n" +
				"3. 今天还没见过的新卡。\n\n" +
				"> 顺序由 `BuildQueue` 一次查出，界面只负责显示。",
			tags: []string{"介绍", "算法"},
		},
		{
			path:  "示例 · 快速上手::基础",
			front: "复习时只用键盘，怎么操作？",
			back: "| 按键 | 动作 |\n| --- | --- |\n" +
				"| `空格` / `回车` | 翻面 |\n" +
				"| `1` `2` `3` `4` | 重来 / 困难 / 良好 / 简单 |\n" +
				"| `U` 或 `⌘Z` | 撤销上一步 |\n" +
				"| `E` | 编辑这张卡片 |\n" +
				"| `Esc` | 回到牌组 |\n\n" +
				"按钮上写着每个评分对应的下次间隔，按之前就能看见后果。",
			tags: []string{"介绍"},
		},
		{
			path:  "示例 · 快速上手::基础",
			front: "为什么复习要**拉开间隔**，而不是一次看很多遍？\n\n![遗忘曲线](forgetting-curve.svg)",
			back: "记忆的强度按幂律衰减：刚学完时掉得最快，之后越来越慢。\n\n" +
				"在**快要忘记**的那一刻复习，记忆被重新加固得最多，间隔也因此可以越拉越长。这就是间隔重复的全部秘密——" +
				"它优化的不是「看过多少次」，而是「在什么时机看」。",
			tags: []string{"原理"},
		},
		{
			path:  "示例 · 快速上手::基础",
			front: "FSRS 用哪两个数字描述一张卡片的记忆状态？",
			back: "- **稳定性 S**：召回概率从 100% 掉到 90% 所需的**天数**。S 越大，间隔越长。\n" +
				"- **难度 D**：1 到 10，越难越大，决定每次复习能让 S 涨多少。\n\n" +
				"由这两个数字可以反推任意时刻的召回概率：\n\n$$R(t, S) = \\left(1 + \\frac{19}{81}\\cdot\\frac{t}{S}\\right)^{-0.5}$$",
			tags: []string{"算法", "fsrs"},
		},
		{
			path:  "示例 · 快速上手::代码",
			front: "这段 Go 会打印什么？\n\n" + code + "go\nfunc main() {\n\ts := []int{1, 2, 3}\n\tfor _, v := range s {\n\t\tdefer fmt.Print(v)\n\t}\n}\n" + code,
			back: "`321`。\n\n`defer` 是栈：函数返回时**后进先出**。" +
				"循环里注册的三次调用依次弹出，于是顺序反过来。\n\n" +
				"想按原顺序打印，就把 `defer` 放进一个闭包里，或者收集起来最后统一执行。",
			tags: []string{"go"},
		},
		{
			path:  "示例 · 快速上手::代码",
			front: "二分查找的时间复杂度是多少？\n\n" + code + "go\nfunc search(a []int, x int) int {\n\tlo, hi := 0, len(a)-1\n\tfor lo <= hi {\n\t\tmid := lo + (hi-lo)/2\n\t\tswitch {\n\t\tcase a[mid] == x:\n\t\t\treturn mid\n\t\tcase a[mid] < x:\n\t\t\tlo = mid + 1\n\t\tdefault:\n\t\t\thi = mid - 1\n\t\t}\n\t}\n\treturn -1\n}\n" + code,
			back: "`O(log n)`。\n\n每一步把候选区间**折半**，所以最多比较 $\\lceil \\log_2 n \\rceil$ 次：" +
				"一百万条数据最多 20 次。\n\n" +
				"前提是序列**有序**——这一条比复杂度更容易被忘记。",
			tags: []string{"算法", "go"},
		},
		{
			path:  "示例 · 快速上手::代码",
			front: "下面这段闭包为什么每次都打印同一个值？\n\n" + code + "go\nfor i := 0; i < 3; i++ {\n\tgo func() { fmt.Println(i) }()\n}\n" + code,
			back: "因为三个 goroutine 共享**同一个** `i`。循环结束时 `i == 3`，谁先被调度就看运气了。\n\n" +
				"两种修法：\n\n" + code + "go\nfor i := 0; i < 3; i++ {\n\ti := i // Go 1.22 起循环变量每轮独立，这行已不必要\n\tgo func() { fmt.Println(i) }()\n}\n" + code,
			tags: []string{"go", "坑"},
		},
		{
			path:  "示例 · 快速上手::公式",
			front: "写出**欧拉恒等式**，并说明它把哪五个常数连在一起。",
			back: "$$e^{i\\pi} + 1 = 0$$\n\n" +
				"它同时出现了 $e$（自然对数的底）、$i$（虚数单位）、$\\pi$（圆周率）、$1$ 和 $0$——" +
				"五个来自完全不同领域的常数，被一次旋转统一在一起。",
			tags: []string{"数学"},
		},
		{
			path:  "示例 · 快速上手::公式",
			front: "一元二次方程 $ax^2 + bx + c = 0$ 的求根公式是？",
			back: "$$x = \\frac{-b \\pm \\sqrt{b^2 - 4ac}}{2a}$$\n\n" +
				"判别式 $\\Delta = b^2 - 4ac$ 决定根的性质：\n\n" +
				"- $\\Delta > 0$：两个不同实根；\n- $\\Delta = 0$：一个重根；\n- $\\Delta < 0$：一对共轭复根。",
			tags: []string{"数学"},
		},
		{
			path:  "示例 · 快速上手::公式",
			front: "计算高斯积分 $\\int_{-\\infty}^{\\infty} e^{-x^2}\\,dx$。",
			back: "$$\\int_{-\\infty}^{\\infty} e^{-x^2}\\,dx = \\sqrt{\\pi}$$\n\n" +
				"标准做法是平方后转成极坐标：\n\n" +
				"$$\\left(\\int e^{-x^2}dx\\right)^2 = \\iint e^{-(x^2+y^2)}\\,dx\\,dy = \\int_0^{2\\pi}\\int_0^{\\infty} e^{-r^2} r\\,dr\\,d\\theta = \\pi$$",
			tags: []string{"数学", "积分"},
		},
		{
			path:  "示例 · 快速上手::公式",
			front: "贝叶斯公式怎么写？它回答的是什么问题？",
			back: "$$P(A \\mid B) = \\frac{P(B \\mid A)\\,P(A)}{P(B)}$$\n\n" +
				"它把「已知 $A$ 时 $B$ 的概率」翻转为「已知 $B$ 时 $A$ 的概率」，是**用证据更新信念**的公式：\n\n" +
				"- $P(A)$：先验；\n- $P(B \\mid A)$：似然；\n- $P(A \\mid B)$：后验。",
			tags: []string{"数学", "概率"},
		},
		{
			path:  "示例 · 快速上手::挖空",
			model: render.Cloze,
			text:  "地球是太阳系由内往外的第 {{c1::三}} 颗行星，也是目前唯一已知存在 {{c2::生命}} 的天体。它的天然卫星是 {{c3::月球::唯一的那颗}}。",
			extra: "挖空卡由**同一段文字**生成多张卡片：`{{c1::…}}` 与 `{{c2::…}}` 各自成为一张，互不干扰。",
			tags:  []string{"常识", "挖空"},
		},
		{
			path:  "示例 · 快速上手::挖空",
			model: render.Cloze,
			text:  "Go 的并发模型里，{{c1::goroutine}} 是极轻量的执行单元，初始栈只有几 KB；它们之间通过 {{c2::channel}} 传递数据，而不是共享内存。",
			extra: "> 「不要通过共享内存来通信，而要通过通信来共享内存。」——Go 的箴言",
			tags:  []string{"go", "挖空"},
		},
		{
			path:  "示例 · 快速上手::挖空",
			model: render.Cloze,
			text:  "FSRS 中，召回概率降到 90% 所经过的天数叫做 {{c1::稳定性 S}}；而取值 1 到 10、表示这张卡有多难的数字叫做 {{c2::难度 D::一个字母}}。",
			tags:  []string{"算法", "挖空"},
		},
		{
			path:  "音乐听辨::音高",
			front: "听一听这段声音，它是哪个音？\n\n[sound:pitch-c4.wav]",
			back: "**C4**（中央 C，约 261.6 Hz）。\n\n" +
				"音频由 Go 侧的 `audio` 包播放，所以音量、速度都在应用里控制，不依赖网页。",
			tags: []string{"听辨"},
		},
		{
			path:  "音乐听辨::音高",
			front: "听一听这段声音，它是哪个音？\n\n[sound:pitch-g4.wav]",
			back:  "**G4**（约 392.0 Hz），比中央 C 高一个纯五度。",
			tags:  []string{"听辨"},
		},
		{
			path:  "音乐听辨::音高",
			front: "这段声音比上一题更高还是更低？\n\n[sound:pitch-c5.wav]",
			back:  "**更高**：C5 约 523.3 Hz，正好是 C4 的两倍——频率翻倍就是高八度。",
			tags:  []string{"听辨"},
		},
		{
			path:  "音乐听辨::音程",
			front: "这两个音构成什么音程？\n\n[sound:interval-fifth.wav]",
			back:  "**纯五度**。频率比约 $3:2$，是除八度外最协和的音程。",
			tags:  []string{"听辨", "音程"},
		},
		{
			path:  "音乐听辨::音程",
			front: "播放速度会影响音高吗？\n\n[sound:interval-fifth.wav]",
			back: "看设置。\n\n" +
				"- 默认**保持音高**（`SetPreservesPitch(true)`）：变速只改变快慢，听辨练习不会跑调；\n" +
				"- 关掉之后是磁带式变速：加快就升调。\n\n" +
				"在「设置 → 音频」里切换，再回来播放同一段声音。",
			tags: []string{"设置"},
		},
	}

	for _, n := range notes {
		deck, err := db.ensureDeck(ctx, n.path)
		if err != nil {
			return err
		}
		note := &Note{
			Deck:  deck.ID,
			Model: n.model,
			Front: n.front,
			Back:  n.back,
			Text:  n.text,
			Extra: n.extra,
			Tags:  n.tags,
		}
		if note.Model == "" {
			note.Model = render.Basic
		}
		if err := db.SaveNote(ctx, note); err != nil {
			return err
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Media

func writeSeedMedia(dir string) error {
	if dir == "" {
		return nil
	}
	if err := ensureDir(dir); err != nil {
		return err
	}
	files := map[string][]byte{
		"pitch-c4.wav":         tone([]float64{261.63}, 0.9),
		"pitch-g4.wav":         tone([]float64{392.00}, 0.9),
		"pitch-c5.wav":         tone([]float64{523.25}, 0.9),
		"interval-fifth.wav":   tone([]float64{261.63, 392.00}, 0.7),
		"forgetting-curve.svg": []byte(forgettingCurveSVG),
	}
	for name, data := range files {
		if err := writeIfMissing(dir, name, data); err != nil {
			return err
		}
	}
	return nil
}

// ensureDir creates the media directory.
func ensureDir(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("store: media directory: %w", err)
	}
	return nil
}

// writeIfMissing writes one media file, leaving an existing one alone so that
// a sound the user replaced is not overwritten on the next start.
func writeIfMissing(dir, name string, data []byte) error {
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("store: write %s: %w", name, err)
	}
	return nil
}

// tone synthesizes a short bell-like phrase, 44.1 kHz mono 16-bit WAV. The
// examples need real audio, and generating it keeps the binary free of samples
// someone else owns.
func tone(freqs []float64, dur float64) []byte {
	const rate = 44100
	per := dur
	total := int(float64(len(freqs)) * per * rate)
	samples := make([]int16, total)
	harmonics := []float64{1, 0.45, 0.22, 0.12, 0.07, 0.04}
	for n, f := range freqs {
		offset := int(float64(n) * per * rate)
		count := int(per * rate)
		for i := 0; i < count && offset+i < total; i++ {
			t := float64(i) / rate
			// A fast attack and an exponential decay make a struck, bell-like
			// tone that is easy to pitch by ear.
			env := math.Exp(-3.2 * t)
			if t < 0.005 {
				env *= t / 0.005
			}
			var v float64
			for h, amp := range harmonics {
				v += amp * math.Sin(2*math.Pi*f*float64(h+1)*t)
			}
			v /= 1.9
			samples[offset+i] = int16(clampFloat(v*env, -1, 1) * 0.72 * 32767)
		}
	}
	return encodeWAV(samples, rate)
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func encodeWAV(samples []int16, rate int) []byte {
	const chanCount, bits = 1, 16
	byteRate := rate * chanCount * bits / 8
	dataLen := len(samples) * 2
	buf := make([]byte, 44+dataLen)
	copy(buf[0:], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:], uint32(36+dataLen))
	copy(buf[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(buf[16:], 16)
	binary.LittleEndian.PutUint16(buf[20:], 1) // PCM
	binary.LittleEndian.PutUint16(buf[22:], chanCount)
	binary.LittleEndian.PutUint32(buf[24:], uint32(rate))
	binary.LittleEndian.PutUint32(buf[28:], uint32(byteRate))
	binary.LittleEndian.PutUint16(buf[32:], chanCount*bits/8)
	binary.LittleEndian.PutUint16(buf[34:], bits)
	copy(buf[36:], "data")
	binary.LittleEndian.PutUint32(buf[40:], uint32(dataLen))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(buf[44+i*2:], uint16(s))
	}
	return buf
}

// forgettingCurveSVG is the illustration of the basic deck's fourth card: three
// decays that differ only in stability.
const forgettingCurveSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 300" width="640" height="300">
<style>
  .bg{fill:#fff}
  .axis{stroke:#d6d9e0;stroke-width:1}
  .grid{stroke:#eceef2;stroke-width:1}
  .label{fill:#6b7280;font:12px ui-sans-serif,system-ui,-apple-system,"Segoe UI",sans-serif}
  .title{fill:#111827;font:600 13px ui-sans-serif,system-ui,-apple-system,"Segoe UI",sans-serif}
  .c1{fill:none;stroke:#6366f1;stroke-width:2.2}
  .c2{fill:none;stroke:#8b5cf6;stroke-width:2.2}
  .c3{fill:none;stroke:#c084fc;stroke-width:2.2}
  .dot{fill:#6366f1}
</style>
<rect class="bg" width="640" height="300" rx="12"/>
<text class="title" x="24" y="28">Remembering decays, but slower each time</text>
<g class="grid">
  <line x1="60" y1="60" x2="60" y2="250"/><line x1="60" y1="250" x2="600" y2="250"/>
  <line x1="60" y1="155" x2="600" y2="155" stroke-dasharray="4 4"/>
</g>
<line class="axis" x1="60" y1="250" x2="600" y2="250"/>
<line class="axis" x1="60" y1="60" x2="60" y2="250"/>
<path class="c1" d="M60 70 C 120 190, 170 226, 260 240 C 360 249, 470 250, 600 250"/>
<path class="c2" d="M60 70 C 200 165, 300 205, 420 228 C 500 241, 560 246, 600 248"/>
<path class="c3" d="M60 70 C 260 130, 400 175, 520 205 C 560 214, 585 219, 600 221"/>
<circle class="dot" cx="60" cy="70" r="3.5"/>
<text class="label" x="68" y="66">review</text>
<text class="label" x="44" y="74" text-anchor="end">100%</text>
<text class="label" x="34" y="159" text-anchor="end">90%</text>
<text class="label" x="34" y="254" text-anchor="end">0%</text>
<text class="label" x="600" y="272" text-anchor="end">time</text>
<text class="label" x="330" y="252">first interval</text>
<text class="label" x="330" y="252"> </text>
<circle cx="330" cy="155" r="3" fill="#8b5cf6"/>
<circle cx="470" cy="155" r="3" fill="#c084fc"/>
</svg>`
