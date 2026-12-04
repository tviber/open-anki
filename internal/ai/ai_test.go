package ai

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"openanki/internal/llm"
)

// fakeStreamer stands in for a provider: it records the request and answers
// with canned text, so no key and no network are involved.
type fakeStreamer struct {
	model string
	reply string
	err   error
	req   llm.Request
	used  *[]string
}

func (f *fakeStreamer) ModelID() string { return f.model }

func (f *fakeStreamer) Stream(ctx context.Context, req llm.Request, onDelta func(string)) (llm.Result, error) {
	f.req = req
	if f.used != nil {
		*f.used = append(*f.used, f.model)
	}
	if f.err != nil {
		return llm.Result{}, f.err
	}
	if onDelta != nil {
		// Three pieces, as a stream would deliver them.
		r := []rune(f.reply)
		step := len(r) / 3
		if step == 0 {
			step = 1
		}
		for i := 0; i < len(r); i += step {
			end := i + step
			if end > len(r) {
				end = len(r)
			}
			onDelta(string(r[i:end]))
		}
	}
	return llm.Result{Text: f.reply, Model: f.model}, nil
}

// testService returns a service whose one provider answers with reply, plus
// the fakes it built so a test can look at the request.
func testService(t *testing.T, cfg Config, reply string) (*Service, *fakeStreamer) {
	t.Helper()
	fake := &fakeStreamer{model: "test-model", reply: reply}
	s := New(cfg, nil)
	s.client = func(p Provider, model, key string) llm.Streamer {
		fake.model = model
		return fake
	}
	return s, fake
}

// oneProvider is a config with a local endpoint, which needs no key.
func oneProvider() Config {
	cfg := Config{Providers: []Provider{{
		ID:          "local",
		Kind:        llm.OpenAI,
		Label:       "本机",
		BaseURL:     "http://localhost:11434/v1",
		TextModel:   "qwen-test",
		VisionModel: "qwen-vl",
	}}}
	cfg.Normalize()
	return cfg
}

func TestExplainStreamsAndCarriesContext(t *testing.T) {
	s, fake := testService(t, oneProvider(), "  先看分母，再通分。  ")
	var got strings.Builder
	text, err := s.Explain(context.Background(), Card{
		Front: "为什么通分要乘同一个数？",
		Back:  "保持分数值不变",
		Model: "basic",
	}, Prompt{Study: "通俗零跳步", Deck: "侧重考试高频"}, func(d string) { got.WriteString(d) })
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if text != "先看分母，再通分。" {
		t.Errorf("text = %q", text)
	}
	if got.String() != "  先看分母，再通分。  " {
		t.Errorf("streamed = %q", got.String())
	}
	sys := fake.req.System
	for _, want := range []string{"学习教练", "为什么通分要乘同一个数？", "通俗零跳步", "侧重考试高频"} {
		if !strings.Contains(sys, want) {
			t.Errorf("system prompt misses %q:\n%s", want, sys)
		}
	}
	if len(fake.req.Messages) != 1 || fake.req.Messages[0].Text != explainAsk {
		t.Errorf("messages = %+v", fake.req.Messages)
	}
}

func TestFollowKeepsHistory(t *testing.T) {
	s, fake := testService(t, oneProvider(), "继续解释")
	history := []Turn{
		{Role: llm.RoleUser, Text: explainAsk},
		{Role: llm.RoleAssistant, Text: "第一次回答"},
	}
	_, err := s.Follow(context.Background(), Card{Front: "卡"}, Prompt{}, history, "那为什么不能只乘分子？", nil)
	if err != nil {
		t.Fatalf("follow: %v", err)
	}
	if len(fake.req.Messages) != 3 {
		t.Fatalf("messages = %d", len(fake.req.Messages))
	}
	if fake.req.Messages[1].Role != llm.RoleAssistant {
		t.Errorf("history role = %v", fake.req.Messages[1].Role)
	}
	if fake.req.Messages[2].Text != "那为什么不能只乘分子？" {
		t.Errorf("question = %q", fake.req.Messages[2].Text)
	}
}

func TestExplainWithoutConfig(t *testing.T) {
	s := New(Config{}, nil)
	_, err := s.Explain(context.Background(), Card{Front: "x"}, Prompt{}, nil)
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("err = %v", err)
	}
	if s.Ready() {
		t.Error("Ready() should be false")
	}
	if !strings.Contains(s.Status(), "还没有添加服务商") {
		t.Errorf("status = %q", s.Status())
	}
}

func TestExplainWithoutKey(t *testing.T) {
	cfg := Config{Providers: []Provider{{
		ID: "cloud", Kind: llm.OpenAI, Label: "OpenAI",
		BaseURL: "https://api.openai.com/v1", TextModel: "gpt-x",
	}}}
	cfg.Normalize()
	keys := NewKeysWith(failingSecrets{}, t.TempDir())
	s := New(cfg, keys)
	s.client = func(p Provider, model, key string) llm.Streamer { return &fakeStreamer{reply: "不该到这里"} }

	_, err := s.Explain(context.Background(), Card{Front: "x"}, Prompt{}, nil)
	if err == nil || !strings.Contains(err.Error(), "API Key") {
		t.Fatalf("err = %v", err)
	}
}

func TestBreakDownDropsCardEcho(t *testing.T) {
	reply := "```json\n" + `{"cards":[
		{"type":"basic","front":"为什么通分要乘同一个数？","back":"保持值不变","why":"卡本身"},
		{"type":"basic","front":"分数的分子和分母同时乘同一个数，分数值会怎样？","back":"不变。","why":"分数的基本性质"},
		{"type":"cloze","text":"分数的{{c1::分子和分母}}同时乘同一个不为零的数，值不变。","why":"基本性质"}
	]}` + "\n```"
	s, _ := testService(t, oneProvider(), reply)
	drafts, err := s.BreakDown(context.Background(), Card{Front: "为什么通分要乘同一个数？"}, Prompt{})
	if err != nil {
		t.Fatalf("breakdown: %v", err)
	}
	if len(drafts) != 2 {
		t.Fatalf("drafts = %d: %+v", len(drafts), drafts)
	}
	for _, d := range drafts {
		if strings.Contains(d.Title(), "为什么通分要乘同一个数") {
			t.Errorf("card itself came back: %+v", d)
		}
	}
	if drafts[1].Type != "cloze" {
		t.Errorf("type = %q", drafts[1].Type)
	}
}

func TestDecodeDraftsCleansAndDedupes(t *testing.T) {
	answer := `这是卡片：
{"cards":[
 {"type":"basic","front":"  TCP 的三次握手是什么？ ","back":"SYN → SYN/ACK → ACK"},
 {"type":"basic","front":"TCP 的三次握手是什么？","back":"重复"},
 {"type":"basic","front":"","back":"没有问题的卡"},
 {"type":"cloze","text":"{{c1::TCP}} 是面向连接的协议。","tags":["#网络","","这个标签特别特别长完全不需要保留下来因为太长了"]},
 {"type":"cloze","text":"没有挖空标记"},
 {"type":"","front":"没写类型也有正面","back":"就按问答处理"}
]}`
	drafts, err := decodeDrafts(answer, 10)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(drafts) != 3 {
		t.Fatalf("drafts = %d: %+v", len(drafts), drafts)
	}
	if drafts[0].Front != "TCP 的三次握手是什么？" {
		t.Errorf("front = %q", drafts[0].Front)
	}
	if drafts[1].Type != "cloze" || len(drafts[1].Tags) != 1 || drafts[1].Tags[0] != "网络" {
		t.Errorf("cloze draft = %+v", drafts[1])
	}
	if drafts[2].Type != "basic" {
		t.Errorf("type = %q", drafts[2].Type)
	}
	if !strings.Contains(drafts[1].Title(), "TCP 是面向连接的协议") {
		t.Errorf("title = %q", drafts[1].Title())
	}
}

func TestDecodeDraftsRejectsProse(t *testing.T) {
	_, err := decodeDrafts("当然可以！这是你的卡片。", 5)
	var shape *ShapeError
	if !errors.As(err, &shape) {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(err.Error(), "没有按要求返回") {
		t.Errorf("err = %v", err)
	}
}

func TestGenerateUsesVisionModel(t *testing.T) {
	cfg := oneProvider()
	cfg.Normalize()
	s, fake := testService(t, cfg, `{"cards":[{"type":"basic","front":"图上写了什么？","back":"根号二"}]}`)
	drafts, err := s.Generate(context.Background(), Source{
		Images: []llm.Image{{MIME: "image/png", Data: []byte("png")}},
		Count:  3,
	}, Prompt{})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(drafts) != 1 || drafts[0].Front != "图上写了什么？" {
		t.Fatalf("drafts = %+v", drafts)
	}
	if fake.model != "qwen-vl" {
		t.Errorf("model = %q, want the vision model", fake.model)
	}
	if len(fake.req.Messages) != 1 || len(fake.req.Messages[0].Images) != 1 {
		t.Errorf("request lost the image: %+v", fake.req.Messages)
	}
	if !fake.req.JSON {
		t.Error("generate should ask for JSON")
	}
	if !strings.Contains(fake.req.Messages[0].Text, "3 张") {
		t.Errorf("prompt = %q", fake.req.Messages[0].Text)
	}
}

func TestGenerateTextRequiresMaterial(t *testing.T) {
	s, _ := testService(t, oneProvider(), "{}")
	if _, err := s.Generate(context.Background(), Source{Text: "  "}, Prompt{}); err == nil {
		t.Fatal("expected an error for empty material")
	}
}

func TestProviderTest(t *testing.T) {
	s, _ := testService(t, oneProvider(), "ok")
	msg, err := s.Test(context.Background(), "local")
	if err != nil {
		t.Fatalf("test: %v", err)
	}
	if !strings.Contains(msg, "可用") || !strings.Contains(msg, "本机") {
		t.Errorf("message = %q", msg)
	}
	if _, err := s.Test(context.Background(), "nope"); err == nil {
		t.Error("expected an error for an unknown provider")
	}
}

// ---------------------------------------------------------------------------
// Keys

// failingSecrets stands in for a platform without a credential store.
type failingSecrets struct{}

func (failingSecrets) Set(string, []byte) error   { return errors.New("unsupported") }
func (failingSecrets) Get(string) ([]byte, error) { return nil, errors.New("unsupported") }
func (failingSecrets) Delete(string) error        { return errors.New("unsupported") }

// memorySecrets is a working credential store.
type memorySecrets struct{ m map[string]string }

func (s *memorySecrets) Set(k string, v []byte) error {
	s.m[k] = string(v)
	return nil
}
func (s *memorySecrets) Get(k string) ([]byte, error) {
	v, ok := s.m[k]
	if !ok {
		return nil, llm.ErrNoKey
	}
	return []byte(v), nil
}
func (s *memorySecrets) Delete(k string) error { delete(s.m, k); return nil }

func TestKeysUseSystemStore(t *testing.T) {
	dir := t.TempDir()
	store := &memorySecrets{m: map[string]string{}}
	keys := NewKeysWith(store, dir)

	if err := keys.Set("p1", "sk-123456"); err != nil {
		t.Fatalf("set: %v", err)
	}
	if got, err := keys.Get("p1"); err != nil || got != "sk-123456" {
		t.Fatalf("get = %q, %v", got, err)
	}
	if keys.InFile() {
		t.Error("nothing should be in the fallback file")
	}
	if _, err := os.Stat(filepath.Join(dir, "ai-keys.json")); !os.IsNotExist(err) {
		t.Error("a fallback file was written")
	}
	if hint := keys.Hint("p1"); hint != "…3456" {
		t.Errorf("hint = %q", hint)
	}
	if err := keys.Delete("p1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := keys.Get("p1"); !errors.Is(err, llm.ErrNoKey) {
		t.Errorf("err = %v", err)
	}
}

func TestKeysFallBackToFile(t *testing.T) {
	dir := t.TempDir()
	keys := NewKeysWith(failingSecrets{}, dir)

	if err := keys.Set("p2", "sk-abcdef"); err != nil {
		t.Fatalf("set: %v", err)
	}
	if !keys.InFile() {
		t.Error("the fallback should be in use")
	}
	if _, err := os.Stat(filepath.Join(dir, "ai-keys.json")); err != nil {
		t.Fatalf("stat: %v", err)
	}

	// A new store over the same directory reads what the old one wrote.
	again := NewKeysWith(failingSecrets{}, dir)
	if got, err := again.Get("p2"); err != nil || got != "sk-abcdef" {
		t.Fatalf("get = %q, %v", got, err)
	}
	if err := again.Delete("p2"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := again.Get("p2"); !errors.Is(err, llm.ErrNoKey) {
		t.Errorf("err = %v", err)
	}
}

func TestConfigNormalizeKeepsTasksHonest(t *testing.T) {
	cfg := Config{
		Providers: []Provider{
			{ID: "a", Kind: llm.OpenAI, Label: "A", BaseURL: "https://a.example/v1/", TextModel: "m1"},
			{ID: "a", Kind: llm.OpenAI, Label: "重复", TextModel: "m2"},
			{ID: "", TextModel: "没有 ID"},
		},
		Text: Task{Provider: "gone", Model: "x"},
	}
	cfg.Normalize()
	if len(cfg.Providers) != 1 {
		t.Fatalf("providers = %+v", cfg.Providers)
	}
	if cfg.Providers[0].BaseURL != "https://a.example/v1" {
		t.Errorf("base = %q", cfg.Providers[0].BaseURL)
	}
	if cfg.Text.Provider != "a" || cfg.Text.Model != "m1" {
		t.Errorf("text task = %+v", cfg.Text)
	}
	if !cfg.Vision.Empty() {
		t.Errorf("vision should be empty: %+v", cfg.Vision)
	}

	cfg.Remove("a")
	if len(cfg.Providers) != 0 || !cfg.Text.Empty() {
		t.Errorf("remove left %+v / %+v", cfg.Providers, cfg.Text)
	}
}

func TestChoicesAndIndex(t *testing.T) {
	cfg := oneProvider()
	text := cfg.Choices(false)
	if len(text) != 1 || text[0].Model != "qwen-test" {
		t.Fatalf("choices = %+v", text)
	}
	if i := cfg.ChoiceIndex(cfg.Text, false); i != 0 {
		t.Errorf("index = %d", i)
	}
	vision := cfg.Choices(true)
	if len(vision) != 1 || vision[0].Model != "qwen-vl" {
		t.Fatalf("vision choices = %+v", vision)
	}
}
