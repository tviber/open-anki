package ai

// Choice is one (provider, model) pair a task can point at, ready for a
// drop-down.
type Choice struct {
	Provider string
	Model    string
	// Label is what a person sees: "Anthropic · claude-sonnet-5-5".
	Label string
}

// Choices lists the pairs that can do a kind of work, in the order the
// providers were added.
func (c Config) Choices(vision bool) []Choice {
	out := make([]Choice, 0, len(c.Providers))
	for _, p := range c.Providers {
		model := p.TextModel
		if vision {
			model = p.VisionModel
		}
		if model == "" {
			continue
		}
		out = append(out, Choice{Provider: p.ID, Model: model, Label: p.Label + " · " + model})
	}
	return out
}

// ChoiceIndex finds where a task sits in Choices, or -1.
func (c Config) ChoiceIndex(t Task, vision bool) int {
	for i, ch := range c.Choices(vision) {
		if ch.Provider == t.Provider && ch.Model == t.Model {
			return i
		}
	}
	return -1
}
