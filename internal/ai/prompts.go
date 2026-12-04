package ai

import (
	"fmt"
	"strings"
)

// Card is the content of the card an action is about: enough for a model to
// talk about the idea, and no more.
type Card struct {
	Front string
	Back  string
	Text  string
	Extra string
	// Model is "basic" or "cloze", as the note stored it.
	Model string
	Tags  []string
}

// ruleBlock is in every prompt. It is what keeps the answers usable as study
// material rather than as chat: no invented facts, no filler, and the same
// language the card is in.
const ruleBlock = `你是一位学习教练，正在和用户一起用间隔重复卡片复习。请遵守：
1. 只讨论这张卡片涉及的知识点，不扩散到无关话题；不确定就说不确定，绝不编造事实、数字或引文。
2. 具体优于概括：先给定义或原因，再给一个最小例子；避免"很重要""很关键"这类空话。
3. 用 Markdown 组织答案：短段落、必要的列表、表格；数学写成 $…$ 或 $$…$$，代码放在带语言标记的代码块里。
4. 不要复述卡片原文充当解释；不要客套开场，不要"希望有帮助"式的收尾，不要反问用户是否理解。
5. 用与卡片相同的语言作答；专业术语可以保留原文，并在括号里给出译名。`

// clip shortens long content so a note of ten thousand characters still fits
// in a request.
func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// cardBlock describes the card in the prompt.
func cardBlock(c Card) string {
	var b strings.Builder
	if strings.TrimSpace(c.Model) == "cloze" || (strings.TrimSpace(c.Text) != "" && strings.Contains(c.Text, "{{c")) {
		b.WriteString("类型：挖空卡\n原文：\n")
		b.WriteString(clip(strings.TrimSpace(c.Text), 1500))
		if strings.TrimSpace(c.Extra) != "" {
			b.WriteString("\n补充：\n")
			b.WriteString(clip(strings.TrimSpace(c.Extra), 800))
		}
	} else {
		b.WriteString("类型：问答卡\n正面：\n")
		b.WriteString(clip(strings.TrimSpace(c.Front), 1200))
		if strings.TrimSpace(c.Back) != "" {
			b.WriteString("\n背面：\n")
			b.WriteString(clip(strings.TrimSpace(c.Back), 1200))
		}
		if strings.TrimSpace(c.Extra) != "" {
			b.WriteString("\n补充：\n")
			b.WriteString(clip(strings.TrimSpace(c.Extra), 800))
		}
	}
	if len(c.Tags) > 0 {
		b.WriteString("\n标签：" + strings.Join(c.Tags, "、"))
	}
	return b.String()
}

// contextBlock is the learner's own preference, which shapes the explanation
// and nothing else.
func contextBlock(p Prompt) string {
	var parts []string
	if s := strings.TrimSpace(p.Study); s != "" {
		parts = append(parts, clip(s, 800))
	}
	if s := strings.TrimSpace(p.Deck); s != "" {
		parts = append(parts, "本牌组："+clip(s, 400))
	}
	return strings.Join(parts, "\n")
}

// systemPrompt assembles the card, the rules and the learner's preference.
func systemPrompt(c Card, p Prompt) string {
	var b strings.Builder
	b.WriteString(ruleBlock)
	b.WriteString("\n\n## 当前卡片\n")
	b.WriteString(cardBlock(c))
	if extra := contextBlock(p); extra != "" {
		b.WriteString("\n\n## 学习偏好\n")
		b.WriteString(extra)
		b.WriteString("\n（学习偏好只影响讲解方式、深浅与举例；上面的要求不变。）")
	}
	return b.String()
}

// explainAsk is the first user turn of an explanation. It also becomes the
// anchor of the follow-up conversation, so a question later has the same frame.
const explainAsk = `请讲透这张卡片背后的知识点。用 Markdown 小标题组织，按需包含下面几块（确实不适用的可以省略，不要凑结构）：
- 一句话：它在讲什么，为什么重要。
- 为什么：推导或直觉解释，必要的分步过程。
- 例子：一个具体、可验算或可对照的例子；语言类学科给一个真实句子。
- 边界：最常见的误区，或最容易与它混淆的概念及区别。`

// ExplainAsk is the prompt that starts an explanation. A caller that keeps the
// transcript for follow-up questions uses it as the first turn.
const ExplainAsk = explainAsk

// variantAsk makes a new question about the same idea instead of repeating the
// card, which is the difference between knowing and reciting.
const variantAsk = `换一个角度考我：围绕同一个核心概念，出一道新的题，情境或问法与当前卡片不同，不要重复卡片里的字面和数字。
按这个格式输出，不要加别的内容：
第一段只有题目，1–3 句。
然后另起一行写「参考要点：」，用两三句话给答案要点，不要展开成长篇解释。`

// breakdownAsk turns a leech into its missing prerequisites.
const breakdownAsk = `这张卡片被反复遗忘，通常说明它依赖的前置概念不牢。请推断最可能缺失的 1–3 个前置概念，并把每个前置变成一张更简单、更原子化的基础卡片。
只输出一个 JSON 对象，不要任何解释文字、不要代码围栏：
{"cards":[{"type":"basic","front":"只问一件事的问题","back":"三句话以内的答案","why":"它补的是哪个前置概念"}]}
要求：front 不能直接重复这张卡片的结论；back 不超过 120 字；不要输出这张卡片本身。`

// generateRules is shared by material in text and material in a picture.
func generateRules(count int) string {
	if count < 1 {
		count = 5
	}
	return fmt.Sprintf(`把下面的材料拆成大约 %d 张原子化的闪卡。
规则：
- 一张卡只考一个点；能用一句话回答的，不要问两件事。
- 定义、术语、公式、代码用法适合挖空时用 type=cloze：text 中用 {{c1::答案}} 标记，最多两个挖空，提示写成 {{c1::答案::提示}}；其余用 type=basic，front 提问、back 作答。
- 公式用 $…$，代码放在带语言标记的代码块里；保留材料里的 Markdown 结构。
- 不编造材料里没有的内容；材料模糊时，卡片只问材料明确说过的。
- 不要出"这段材料讲了什么"这类概括题。
只输出一个 JSON 对象，不要任何解释文字、不要代码围栏：
{"cards":[{"type":"basic","front":"…","back":"…"},{"type":"cloze","text":"…{{c1::…}}…"}]}`, count)
}

const imagePreamble = `材料在一张图片里：先辨认其中的文字、公式、代码或图表的含义，再拆成卡片。看不清的部分不要猜，也不要出现在卡片里。
`

const textPreamble = `材料如下（可能是笔记片段、教材段落或代码）：

`
