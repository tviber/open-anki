// Package ai is the app's model layer: the settings the AI section edits, the
// keys it keeps, and the five things a learner asks of a model —讲透, 追问,
// 拆解前置, 换个角度, and 把材料拆成卡片.
//
// Nothing here knows about windows or widgets: every task takes a card and a
// study context and returns text or drafts, so the window can stream it into
// whatever surface fits and a test can run it against a fake provider.
package ai

import (
	"strings"

	"openanki/internal/llm"
)

// Provider is one configured service: where it is, which models to use, and a
// hint of the key that is stored for it. The key itself never lives here; it is
// kept by Keys, in the system credential store when there is one.
type Provider struct {
	ID          string   `json:"id"`
	Kind        llm.Kind `json:"kind"`
	Label       string   `json:"label"`
	BaseURL     string   `json:"baseURL"`
	TextModel   string   `json:"textModel"`
	VisionModel string   `json:"visionModel"`
	KeyHint     string   `json:"keyHint,omitempty"`
}

// Wired reports whether the provider can answer a text request.
func (p Provider) Wired() bool { return strings.TrimSpace(p.TextModel) != "" }

// Sees reports whether the provider can read a picture.
func (p Provider) Sees() bool { return strings.TrimSpace(p.VisionModel) != "" }

// KeyOptional reports whether the endpoint is one that lives on this machine
// and so needs no key: a local runtime rather than a hosted API.
func (p Provider) KeyOptional() bool {
	u := strings.ToLower(p.BaseURL)
	for _, host := range []string{"localhost", "127.0.0.1", "0.0.0.0", "[::1]", ".local", "host.docker.internal"} {
		if strings.Contains(u, host) {
			return true
		}
	}
	return false
}

// Task names the provider and model a kind of work goes to.
type Task struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

// Empty reports whether the task points nowhere.
func (t Task) Empty() bool { return t.Provider == "" || t.Model == "" }

// Config is everything the AI settings hold. It is stored as one JSON row, so
// that a new field needs no migration.
type Config struct {
	Providers []Provider `json:"providers"`
	// Text is the model for explanations, variants and card making.
	Text Task `json:"text"`
	// Vision is the model that reads pictures, when it differs.
	Vision Task `json:"vision"`
	// Study is the learner's standing preference, in their own words, for
	// every prompt: "通俗、不跳步", "只讲考试高频".
	Study string `json:"study"`
	// Decks adds to Study for one deck path.
	Decks map[string]string `json:"decks,omitempty"`
}

// Provider looks one up by id.
func (c Config) Provider(id string) (Provider, bool) {
	for _, p := range c.Providers {
		if p.ID == id {
			return p, true
		}
	}
	return Provider{}, false
}

// Task resolves a task to the client it names, or the first usable provider.
func (c Config) taskFor(t Task, vision bool) (Provider, string, bool) {
	if p, ok := c.Provider(t.Provider); ok {
		model := strings.TrimSpace(t.Model)
		if !vision && p.Wired() && model != "" {
			return p, model, true
		}
		if vision && p.Sees() && model != "" {
			return p, model, true
		}
	}
	for _, p := range c.Providers {
		if vision && p.Sees() {
			return p, p.VisionModel, true
		}
		if !vision && p.Wired() {
			return p, p.TextModel, true
		}
	}
	return Provider{}, "", false
}

// Prompt is the study context a task runs under.
type Prompt struct {
	// Study is the standing preference.
	Study string
	// Deck is the extra note for the deck the card is in.
	Deck string
}

// PromptFor builds the context of one deck. A note written on a parent deck
// applies to everything below it, so a note on 日语入门 reaches its subdecks
// too; the closest note wins.
func (c Config) PromptFor(deck string) Prompt {
	p := Prompt{Study: c.Study}
	for path := deck; path != ""; path = parentDeck(path) {
		if note := strings.TrimSpace(c.Decks[path]); note != "" {
			p.Deck = note
			break
		}
	}
	return p
}

// parentDeck is the deck path one level up, or "" at the root.
func parentDeck(path string) string {
	if i := strings.LastIndex(path, "::"); i >= 0 {
		return path[:i]
	}
	return ""
}

// Normalize repairs a config read from disk: drop entries that cannot work,
// keep task pointers honest, and give the endpoints their canonical form.
func (c *Config) Normalize() {
	seen := map[string]bool{}
	kept := make([]Provider, 0, len(c.Providers))
	for _, p := range c.Providers {
		p.ID = strings.TrimSpace(p.ID)
		p.Label = strings.TrimSpace(p.Label)
		p.TextModel = strings.TrimSpace(p.TextModel)
		p.VisionModel = strings.TrimSpace(p.VisionModel)
		if p.ID == "" || seen[p.ID] {
			continue
		}
		if p.Kind == "" {
			p.Kind = llm.OpenAI
		}
		if p.Label == "" {
			p.Label = llm.SpecForKind(p.Kind).Name
		}
		p.BaseURL = llm.NormalizeBase(p.Kind, p.BaseURL)
		seen[p.ID] = true
		kept = append(kept, p)
	}
	c.Providers = kept

	if p, model, ok := c.taskFor(c.Text, false); ok {
		c.Text = Task{Provider: p.ID, Model: model}
	} else {
		c.Text = Task{}
	}
	// Reading pictures is optional: when nothing can, say so instead of
	// pointing at a model that cannot.
	if p, model, ok := c.taskFor(c.Vision, true); ok {
		c.Vision = Task{Provider: p.ID, Model: model}
	} else {
		c.Vision = Task{}
	}
	if c.Decks != nil {
		for path, note := range c.Decks {
			if strings.TrimSpace(note) == "" {
				delete(c.Decks, path)
			}
		}
	}
}

// Add inserts or replaces a provider.
func (c *Config) Add(p Provider) {
	for i := range c.Providers {
		if c.Providers[i].ID == p.ID {
			c.Providers[i] = p
			c.Normalize()
			return
		}
	}
	c.Providers = append(c.Providers, p)
	c.Normalize()
}

// Remove deletes a provider and any task that pointed at it.
func (c *Config) Remove(id string) {
	kept := c.Providers[:0]
	for _, p := range c.Providers {
		if p.ID != id {
			kept = append(kept, p)
		}
	}
	c.Providers = kept
	if c.Text.Provider == id {
		c.Text = Task{}
	}
	if c.Vision.Provider == id {
		c.Vision = Task{}
	}
	c.Normalize()
}
