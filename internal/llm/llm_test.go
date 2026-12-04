package llm

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// sseServer answers with a stream, after recording the request it received.
func sseServer(t *testing.T, events []string, check func(*http.Request, map[string]any)) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		if check != nil {
			check(r, body)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		for _, e := range events {
			io.WriteString(w, "data: "+e+"\n\n")
		}
	}))
}

func TestStreamOpenAI(t *testing.T) {
	var got map[string]any
	srv := sseServer(t, []string{
		`{"choices":[{"delta":{"content":"光的"}}]}`,
		`{"choices":[{"delta":{"content":"折射"}}]}`,
		`{"choices":[{"delta":{}}],"usage":{"prompt_tokens":31,"completion_tokens":7}}`,
		`[DONE]`,
	}, func(r *http.Request, body map[string]any) {
		got = body
		if auth := r.Header.Get("Authorization"); auth != "Bearer sk-test" {
			t.Errorf("authorization = %q", auth)
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path = %q", r.URL.Path)
		}
	})
	defer srv.Close()

	c := NewClient(OpenAI, srv.URL+"/v1", "sk-test", "gpt-test")
	var deltas []string
	res, err := c.Stream(context.Background(), Request{
		System:    "你是老师",
		Messages:  []Message{{Role: RoleUser, Text: "解释折射"}},
		MaxTokens: 300,
		JSON:      true,
	}, func(s string) { deltas = append(deltas, s) })
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if res.Text != "光的折射" {
		t.Errorf("text = %q", res.Text)
	}
	if len(deltas) != 2 || deltas[1] != "折射" {
		t.Errorf("deltas = %v", deltas)
	}
	if res.Usage.In != 31 || res.Usage.Out != 7 {
		t.Errorf("usage = %+v", res.Usage)
	}

	msgs, _ := got["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("messages = %v", got["messages"])
	}
	first, _ := msgs[0].(map[string]any)
	if first["role"] != "system" || first["content"] != "你是老师" {
		t.Errorf("system message = %v", first)
	}
	if rf, _ := got["response_format"].(map[string]any); rf["type"] != "json_object" {
		t.Errorf("response_format = %v", got["response_format"])
	}
	if got["stream"] != true {
		t.Errorf("stream = %v", got["stream"])
	}
	if so, _ := got["stream_options"].(map[string]any); so["include_usage"] != true {
		t.Errorf("stream_options = %v", got["stream_options"])
	}
}

func TestStreamOpenAIVision(t *testing.T) {
	var got map[string]any
	srv := sseServer(t, []string{`{"choices":[{"delta":{"content":"ok"}}]}`, `[DONE]`},
		func(_ *http.Request, body map[string]any) { got = body })
	defer srv.Close()

	c := NewClient(OpenAI, srv.URL+"/v1", "", "local")
	_, err := c.Stream(context.Background(), Request{Messages: []Message{{
		Role:   RoleUser,
		Text:   "读这张图",
		Images: []Image{{MIME: "image/png", Data: []byte("png")}},
	}}}, nil)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	msgs, _ := got["messages"].([]any)
	m, _ := msgs[0].(map[string]any)
	parts, ok := m["content"].([]any)
	if !ok || len(parts) != 2 {
		t.Fatalf("content = %v", m["content"])
	}
	img, _ := parts[1].(map[string]any)
	url, _ := img["image_url"].(map[string]any)
	if s, _ := url["url"].(string); !strings.HasPrefix(s, "data:image/png;base64,") {
		t.Errorf("image url = %q", s)
	}
}

func TestOpenAIWholeResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"content":"整段回答"}}],"usage":{"prompt_tokens":3,"completion_tokens":4}}`)
	}))
	defer srv.Close()

	c := NewClient(OpenAI, srv.URL+"/v1", "k", "m")
	res, err := c.Stream(context.Background(), Request{Messages: []Message{{Text: "hi"}}}, nil)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if res.Text != "整段回答" || res.Usage.Out != 4 {
		t.Errorf("result = %+v", res)
	}
}

func TestOpenAIRetriesWithoutStreamOptions(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		raw, _ := io.ReadAll(r.Body)
		if strings.Contains(string(raw), "stream_options") {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"error":{"message":"Unrecognized request argument: stream_options"}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"好了\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()

	c := NewClient(OpenAI, srv.URL, "k", "m")
	res, err := c.Stream(context.Background(), Request{Messages: []Message{{Text: "hi"}}}, nil)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if calls != 2 || res.Text != "好了" {
		t.Errorf("calls = %d, text = %q", calls, res.Text)
	}
}

func TestStreamAnthropic(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got)
		if r.Header.Get("x-api-key") != "ak" {
			t.Errorf("api key = %q", r.Header.Get("x-api-key"))
		}
		if r.Header.Get("anthropic-version") == "" {
			t.Error("no anthropic-version")
		}
		if r.URL.Path != "/v1/messages" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		events := []string{
			`{"type":"message_start","message":{"usage":{"input_tokens":12,"output_tokens":0}}}`,
			`{"type":"content_block_delta","delta":{"type":"text_delta","text":"先看"}}`,
			`{"type":"content_block_delta","delta":{"type":"text_delta","text":"分母"}}`,
			`{"type":"message_delta","usage":{"output_tokens":9}}`,
			`{"type":"message_stop"}`,
		}
		for _, e := range events {
			io.WriteString(w, "event: x\ndata: "+e+"\n\n")
		}
	}))
	defer srv.Close()

	c := NewClient(Anthropic, srv.URL, "ak", "claude-test")
	res, err := c.Stream(context.Background(), Request{
		System:   "严格按步骤",
		Messages: []Message{{Role: RoleUser, Text: "为什么通分"}},
	}, nil)
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if res.Text != "先看分母" {
		t.Errorf("text = %q", res.Text)
	}
	if res.Usage.In != 12 || res.Usage.Out != 9 {
		t.Errorf("usage = %+v", res.Usage)
	}
	if got["system"] != "严格按步骤" {
		t.Errorf("system = %v", got["system"])
	}
	if mt, _ := got["max_tokens"].(float64); mt <= 0 {
		t.Errorf("max_tokens = %v", got["max_tokens"])
	}
}

func TestStreamGemini(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got)
		if r.Header.Get("x-goog-api-key") != "gkey" {
			t.Errorf("key = %q", r.Header.Get("x-goog-api-key"))
		}
		if !strings.Contains(r.URL.Path, "models/gemini-test:streamGenerateContent") {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.URL.Query().Get("alt") != "sse" {
			t.Errorf("query = %q", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, `data: {"candidates":[{"content":{"parts":[{"text":"第一"}]}}]}`+"\n\n")
		io.WriteString(w, `data: {"candidates":[{"content":{"parts":[{"text":"步"}]}}],"usageMetadata":{"promptTokenCount":8,"candidatesTokenCount":2}}`+"\n\n")
	}))
	defer srv.Close()

	c := NewClient(Gemini, srv.URL, "gkey", "gemini-test")
	var deltas []string
	res, err := c.Stream(context.Background(), Request{
		System:   "你就当助教",
		Messages: []Message{{Role: RoleUser, Text: "讲一下", Images: []Image{{MIME: "image/jpeg", Data: []byte("jpg")}}}},
	}, func(s string) { deltas = append(deltas, s) })
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if res.Text != "第一步" || len(deltas) != 2 {
		t.Errorf("text = %q deltas = %v", res.Text, deltas)
	}
	if res.Usage.In != 8 || res.Usage.Out != 2 {
		t.Errorf("usage = %+v", res.Usage)
	}
	if _, ok := got["systemInstruction"]; !ok {
		t.Errorf("no systemInstruction: %v", got)
	}
}

func TestAPIErrorCarriesProviderMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"error":{"message":"Incorrect API key provided","code":"invalid_api_key"}}`)
	}))
	defer srv.Close()

	c := NewClient(OpenAI, srv.URL+"/v1", "bad", "m")
	_, err := c.Stream(context.Background(), Request{Messages: []Message{{Text: "hi"}}}, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v", err)
	}
	if apiErr.Status != 401 || !strings.Contains(apiErr.Error(), "Incorrect API key") {
		t.Errorf("err = %v", apiErr)
	}
	if apiErr.Retryable() {
		t.Error("401 should not be retryable")
	}
}

func TestCanceledRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, `data: {"choices":[{"delta":{"content":"a"}}]}`+"\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	c := NewClient(OpenAI, srv.URL+"/v1", "k", "m")
	go func() {
		for range make([]int, 1) {
			cancel()
		}
	}()
	_, err := c.Stream(ctx, Request{Messages: []Message{{Text: "hi"}}}, nil)
	if err == nil {
		t.Fatal("expected an error after cancel")
	}
}

func TestExtractJSON(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{`{"cards":[]}`, `{"cards":[]}`, true},
		{"这是卡片：\n```json\n{\"cards\":[{\"front\":\"含 } 的\"}]}\n```\n希望有用", `{"cards":[{"front":"含 } 的"}]}`, true},
		{`[1,{"a":"b"}]`, `[1,{"a":"b"}]`, true},
		{`没有 JSON`, ``, false},
	}
	for _, c := range cases {
		got, ok := ExtractJSON(c.in)
		if ok != c.ok || got != c.want {
			t.Errorf("ExtractJSON(%q) = %q, %v", c.in, got, ok)
		}
	}
}

func TestNormalizeBase(t *testing.T) {
	cases := []struct {
		kind     Kind
		in, want string
	}{
		{OpenAI, "https://api.deepseek.com/v1/", "https://api.deepseek.com/v1"},
		{OpenAI, "https://api.openai.com/v1/chat/completions", "https://api.openai.com/v1"},
		{Anthropic, "https://api.anthropic.com/v1/messages", "https://api.anthropic.com"},
		{Gemini, "https://generativelanguage.googleapis.com/v1beta", "https://generativelanguage.googleapis.com"},
		{OpenAI, "", "https://api.openai.com/v1"},
	}
	for _, c := range cases {
		if got := NormalizeBase(c.kind, c.in); got != c.want {
			t.Errorf("NormalizeBase(%s, %q) = %q, want %q", c.kind, c.in, got, c.want)
		}
	}
}
