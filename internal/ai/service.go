package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"openanki/internal/llm"
)

// ErrNotConfigured is returned when a task needs a model and none is set up.
// The window treats it as "the AI entry stays hidden", not as a failure.
var ErrNotConfigured = errors.New("ai: 还没有配置可用的模型")

// Turn is one message of a follow-up conversation.
type Turn struct {
	Role llm.Role
	Text string
}

// Source is what cards are made from: pasted text, pictures, or both.
type Source struct {
	Text        string
	Images      []llm.Image
	Instruction string
	Count       int
}

// Service runs the app's AI tasks. It holds the settings and a way to build a
// provider client, which a test replaces with a fake.
type Service struct {
	mu   sync.RWMutex
	cfg  Config
	keys *Keys
	// client builds the streamer for one provider, model and key. Wired to
	// llm.NewClient in New; a test swaps in a fake.
	client func(p Provider, model, key string) llm.Streamer
}

// New returns a service over a config and a key store.
func New(cfg Config, keys *Keys) *Service {
	s := &Service{cfg: cfg, keys: keys}
	s.client = func(p Provider, model, key string) llm.Streamer {
		if key == "" && keys != nil {
			if v, err := keys.Get(p.ID); err == nil {
				key = v
			}
		}
		c := llm.NewClient(p.Kind, p.BaseURL, key, model)
		c.HTTP.Timeout = 0
		return c
	}
	return s
}

// Config returns a copy of the settings.
func (s *Service) Config() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

// SetConfig replaces the settings; the next task uses them.
func (s *Service) SetConfig(cfg Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg = cfg
}

// Ready reports whether text tasks can run.
func (s *Service) Ready() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, _, ok := s.cfg.taskFor(s.cfg.Text, false)
	return ok
}

// VisionReady reports whether a picture can be read.
func (s *Service) VisionReady() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, _, ok := s.cfg.taskFor(s.cfg.Vision, true)
	return ok
}

// Status is one sentence for the settings header.
func (s *Service) Status() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.cfg.Providers) == 0 {
		return "还没有添加服务商。复习、制卡与统计都不依赖它，随时可以配置。"
	}
	p, model, ok := s.cfg.taskFor(s.cfg.Text, false)
	if !ok {
		return "服务商还没有可用的文本模型，AI 入口保持隐藏。"
	}
	return "已就绪：" + p.Label + " · " + model
}

// streamer resolves the model for a task kind and checks that it can be used.
func (s *Service) streamer(vision bool) (llm.Streamer, error) {
	s.mu.RLock()
	cfg := s.cfg
	build := s.client
	s.mu.RUnlock()

	p, model, ok := cfg.taskFor(cfg.Text, vision)
	if vision {
		p, model, ok = cfg.taskFor(cfg.Vision, true)
	}
	if !ok {
		return nil, ErrNotConfigured
	}
	if !p.KeyOptional() {
		key := ""
		if s.keys != nil {
			v, err := s.keys.Get(p.ID)
			if err != nil {
				return nil, fmt.Errorf("「%s」缺少 API Key：请到设置里的 AI 模型填写", p.Label)
			}
			key = v
		}
		if strings.TrimSpace(key) == "" {
			return nil, fmt.Errorf("「%s」缺少 API Key：请到设置里的 AI 模型填写", p.Label)
		}
	}
	return build(p, model, ""), nil
}

// ask runs one conversation and returns the whole answer.
func (s *Service) ask(ctx context.Context, card Card, p Prompt, turns []Turn, maxTokens int, temperature float64, jsonMode bool, onDelta func(string)) (string, error) {
	client, err := s.streamer(false)
	if err != nil {
		return "", err
	}
	req := llm.Request{
		System:      systemPrompt(card, p),
		MaxTokens:   maxTokens,
		Temperature: temperature,
		JSON:        jsonMode,
	}
	for _, t := range turns {
		req.Messages = append(req.Messages, llm.Message{Role: t.Role, Text: t.Text})
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	res, err := client.Stream(ctx, req, onDelta)
	if err != nil {
		return "", err
	}
	return llm.TrimAnswer(res.Text), nil
}

// Explain streams an explanation of the card, from its first token.
func (s *Service) Explain(ctx context.Context, card Card, p Prompt, onDelta func(string)) (string, error) {
	return s.ask(ctx, card, p, []Turn{{Role: llm.RoleUser, Text: explainAsk}}, 1800, 0.4, false, onDelta)
}

// Follow answers a question about the card, in the context of what has already
// been said: history is the explanation and the questions before this one.
func (s *Service) Follow(ctx context.Context, card Card, p Prompt, history []Turn, question string, onDelta func(string)) (string, error) {
	q := strings.TrimSpace(question)
	if q == "" {
		return "", errors.New("ai: 问题是空的")
	}
	turns := make([]Turn, 0, len(history)+1)
	turns = append(turns, history...)
	turns = append(turns, Turn{Role: llm.RoleUser, Text: q})
	return s.ask(ctx, card, p, turns, 1400, 0.4, false, onDelta)
}

// Variant asks the same idea a different way, to tell understanding from
// reciting the card.
func (s *Service) Variant(ctx context.Context, card Card, p Prompt, onDelta func(string)) (string, error) {
	return s.ask(ctx, card, p, []Turn{{Role: llm.RoleUser, Text: variantAsk}}, 900, 0.85, false, onDelta)
}

// BreakDown proposes the prerequisites a repeatedly forgotten card is missing.
func (s *Service) BreakDown(ctx context.Context, card Card, p Prompt) ([]Draft, error) {
	answer, err := s.ask(ctx, card, p, []Turn{{Role: llm.RoleUser, Text: breakdownAsk}}, 1400, 0.3, true, nil)
	if err != nil {
		return nil, err
	}
	drafts, err := decodeDrafts(answer, 3)
	if err != nil {
		return nil, err
	}
	return dropEchoes(drafts, card), nil
}

// Generate turns material into drafts. A picture goes to the vision model; text
// goes to the text model.
func (s *Service) Generate(ctx context.Context, src Source, p Prompt) ([]Draft, error) {
	vision := len(src.Images) > 0
	if strings.TrimSpace(src.Text) == "" && !vision {
		return nil, errors.New("ai: 没有可拆分的材料")
	}
	if vision && !s.VisionReady() {
		return nil, errors.New("ai: 还没有配置能读图的视觉模型")
	}
	client, err := s.streamer(vision)
	if err != nil {
		return nil, err
	}

	count := src.Count
	if count < 1 {
		count = 5
	}
	if count > 20 {
		count = 20
	}
	var b strings.Builder
	b.WriteString(generateRules(count))
	if s := strings.TrimSpace(src.Instruction); s != "" {
		b.WriteString("\n\n额外要求：" + clip(s, 400))
	}
	b.WriteString("\n\n")
	if vision {
		b.WriteString(imagePreamble)
		if txt := strings.TrimSpace(src.Text); txt != "" {
			b.WriteString("\n随图附带的说明：\n" + clip(txt, 1500))
		}
	} else {
		b.WriteString(textPreamble + clip(strings.TrimSpace(src.Text), 12000))
	}

	req := llm.Request{
		System:      systemPrompt(Card{}, p),
		Messages:    []llm.Message{{Role: llm.RoleUser, Text: b.String(), Images: src.Images}},
		MaxTokens:   4096,
		Temperature: 0.35,
		JSON:        true,
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()

	res, err := client.Stream(ctx, req, nil)
	if err != nil {
		return nil, err
	}
	drafts, err := decodeDrafts(res.Text, count+3)
	if err != nil {
		return nil, err
	}
	if len(drafts) == 0 {
		return nil, errNoCards(res.Text)
	}
	return drafts, nil
}

// Test checks one configured provider end to end.
func (s *Service) Test(ctx context.Context, id string) (string, error) {
	s.mu.RLock()
	p, ok := s.cfg.Provider(id)
	s.mu.RUnlock()
	if !ok {
		return "", errors.New("ai: 找不到这个服务商")
	}
	return s.TestProvider(ctx, p, "")
}

// TestProvider checks an endpoint, a key and a model, including a provider the
// settings have not saved yet. An empty key takes the one stored for the id.
func (s *Service) TestProvider(ctx context.Context, p Provider, key string) (string, error) {
	if !p.Wired() {
		return "", errors.New("ai: 还没有填写模型 ID")
	}
	if strings.TrimSpace(key) == "" && s.keys != nil {
		if v, err := s.keys.Get(p.ID); err == nil {
			key = v
		}
	}
	if strings.TrimSpace(key) == "" && !p.KeyOptional() {
		return "", llm.ErrNoKey
	}
	s.mu.RLock()
	build := s.client
	s.mu.RUnlock()
	client := build(p, p.TextModel, key)
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	res, err := client.Stream(ctx, llm.Request{
		Messages:  []llm.Message{{Role: llm.RoleUser, Text: "这是一次连通性测试。只回复两个字母：ok"}},
		MaxTokens: 24,
	}, nil)
	if err != nil {
		return "", err
	}
	reply := strings.TrimSpace(res.Text)
	if len([]rune(reply)) > 60 {
		reply = string([]rune(reply)[:60]) + "…"
	}
	name := p.Label
	if name == "" {
		name = p.TextModel
	}
	return fmt.Sprintf("%s · %s 可用（返回 %q）", name, p.TextModel, reply), nil
}

// dropEchoes removes drafts that merely repeat the card being broken down: the
// point of a breakdown is the step before it.
func dropEchoes(drafts []Draft, card Card) []Draft {
	origin := plain(card.Front) + " " + plain(card.Text)
	origin = strings.Join(strings.Fields(origin), " ")
	var out []Draft
	for _, d := range drafts {
		title := d.Title()
		if title != "" && strings.Contains(origin, title) {
			continue
		}
		out = append(out, d)
	}
	return out
}
