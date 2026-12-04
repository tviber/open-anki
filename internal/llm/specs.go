package llm

import "strings"

// Spec is one entry of the provider list the settings offer: a protocol, a
// default endpoint, and the model IDs that were current when this was written.
// Every field is a suggestion the user may replace, because model names change
// faster than an app does.
type Spec struct {
	// Name is what the settings call it.
	Name string
	// Kind is the wire protocol it speaks.
	Kind Kind
	// BaseURL is where its API is, "" when the user must supply one.
	BaseURL string
	// TextModel is a sensible model for explanations and card making.
	TextModel string
	// VisionModel is a model that reads pictures, "" when the provider has
	// none, so that the settings can leave the field empty.
	VisionModel string
	// Note is one line of guidance, shown under the fields.
	Note string
}

// Specs are the providers the settings can add with one choice.
var Specs = []Spec{
	{
		Name:        "OpenAI",
		Kind:        OpenAI,
		BaseURL:     "https://api.openai.com/v1",
		TextModel:   "gpt-6.1-sol",
		VisionModel: "gpt-6.1-sol",
	},
	{
		Name:        "Anthropic",
		Kind:        Anthropic,
		BaseURL:     "https://api.anthropic.com",
		TextModel:   "claude-sonnet-5-5",
		VisionModel: "claude-sonnet-5-5",
	},
	{
		Name:        "Google Gemini",
		Kind:        Gemini,
		BaseURL:     "https://generativelanguage.googleapis.com",
		TextModel:   "gemini-3.8-flash",
		VisionModel: "gemini-3.8-flash",
	},
	{
		Name:        "DeepSeek",
		Kind:        OpenAI,
		BaseURL:     "https://api.deepseek.com/v1",
		TextModel:   "deepseek-v4.1-flash",
		VisionModel: "",
		Note:        "DeepSeek 没有视觉模型，读图任务可以另配一个服务商。",
	},
	{
		Name:        "OpenRouter",
		Kind:        OpenAI,
		BaseURL:     "https://openrouter.ai/api/v1",
		TextModel:   "openai/gpt-6.1-sol",
		VisionModel: "openai/gpt-6.1-sol",
		Note:        "一个 Key 用上多家模型，模型 ID 形如 openai/gpt-6.1-sol。",
	},
	{
		Name:        "自定义 OpenAI 兼容",
		Kind:        OpenAI,
		BaseURL:     "",
		TextModel:   "",
		VisionModel: "",
		Note:        "任何兼容 /chat/completions 的端点，包括本机的 Ollama、LM Studio。",
	},
}

// SpecByName finds a provider's entry, or the custom one.
func SpecByName(name string) Spec {
	for _, s := range Specs {
		if s.Name == name {
			return s
		}
	}
	return Specs[len(Specs)-1]
}

// SpecForKind returns the first entry speaking a protocol, for a default
// endpoint when the user cleared the field.
func SpecForKind(kind Kind) Spec {
	for _, s := range Specs {
		if s.Kind == kind && s.BaseURL != "" {
			return s
		}
	}
	return Specs[0]
}

// DefaultBase is the endpoint a protocol uses when none is given.
func DefaultBase(kind Kind) string { return SpecForKind(kind).BaseURL }

// NormalizeBase turns a URL the user typed into the root the client appends
// paths to, so that pasting a full endpoint still works.
func NormalizeBase(kind Kind, base string) string {
	b := strings.TrimSpace(base)
	if b == "" {
		return DefaultBase(kind)
	}
	b = strings.TrimRight(b, "/")
	switch kind {
	case Anthropic:
		b = strings.TrimSuffix(b, "/v1/messages")
		b = strings.TrimSuffix(b, "/v1")
	case Gemini:
		b = strings.TrimSuffix(b, "/v1beta/openai")
		b = strings.TrimSuffix(b, "/v1beta")
		if i := strings.Index(b, "/models/"); i >= 0 {
			b = b[:i]
		}
	case OpenAI:
		b = strings.TrimSuffix(b, "/chat/completions")
	}
	return strings.TrimRight(b, "/")
}
