// Package llm calls the text models of several providers behind one interface.
//
// The wire protocols differ more than they look. OpenAI streams chat
// completions as server-sent events carrying deltas, Anthropic streams typed
// events (message_start, content_block_delta, message_delta), and Gemini
// streams whole candidate snapshots. This package turns all three into one
// Streamer: a request goes in, text arrives through a callback while it is
// produced, and a Result comes back at the end.
//
// The package knows nothing about flash cards, settings or storage. It depends
// only on net/http, so a provider can be added by writing one file here.
package llm

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Kind is a provider's wire protocol, not its brand: DeepSeek, OpenRouter and
// a local runtime all speak OpenAI.
type Kind string

const (
	OpenAI    Kind = "openai"
	Anthropic Kind = "anthropic"
	Gemini    Kind = "gemini"
)

// Role is who wrote a message.
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Image is a picture attached to a message, for a model that reads them.
type Image struct {
	MIME string
	Data []byte
}

// Message is one turn of a conversation.
type Message struct {
	Role   Role
	Text   string
	Images []Image
}

// Request is one call of a model. System goes in the provider's own place for
// it, which is a field for Anthropic and Gemini and a message for OpenAI.
type Request struct {
	System      string
	Messages    []Message
	MaxTokens   int
	Temperature float64
	JSON        bool
}

// Usage is what the call cost, when the provider reports it.
type Usage struct {
	In  int
	Out int
}

// Result is what a call produced.
type Result struct {
	Text  string
	Usage Usage
	Model string
}

// Streamer is what the rest of the app talks to: a provider, or a fake in a
// test. Stream calls onDelta for each piece of text as it arrives, and returns
// the whole answer at the end; onDelta may be nil.
type Streamer interface {
	Stream(ctx context.Context, req Request, onDelta func(string)) (Result, error)
	ModelID() string
}

var (
	// ErrNoKey is returned when a provider that needs a key has none.
	ErrNoKey = errors.New("llm: 没有配置 API Key")
	// ErrEmpty is returned when a model answered with nothing at all.
	ErrEmpty = errors.New("llm: 模型没有返回内容")
	// ErrCanceled is returned when the caller stopped the call.
	ErrCanceled = errors.New("llm: 已取消")
)

// APIError is a refusal from the provider, with what its status means.
type APIError struct {
	Provider string
	Status   int
	Message  string
}

func (e *APIError) Error() string {
	msg := strings.TrimSpace(e.Message)
	if msg == "" {
		msg = http.StatusText(e.Status)
	}
	return fmt.Sprintf("%s 返回 %d：%s", e.Provider, e.Status, msg)
}

// Retryable reports whether trying again later could work: rate limits and
// server faults, not a bad key or a missing model.
func (e *APIError) Retryable() bool {
	return e.Status == http.StatusTooManyRequests || e.Status >= 500
}

// Client is one provider endpoint with one model.
type Client struct {
	Kind    Kind
	BaseURL string
	Key     string
	Model   string
	HTTP    *http.Client
}

// NewClient returns a client for one model. An empty base URL takes the
// provider's default, so that a provider entry can leave it out.
func NewClient(kind Kind, baseURL, key, model string) *Client {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultBase(kind)
	}
	return &Client{
		Kind:    kind,
		BaseURL: NormalizeBase(kind, baseURL),
		Key:     strings.TrimSpace(key),
		Model:   strings.TrimSpace(model),
		HTTP:    defaultHTTP(),
	}
}

// ModelID is the model this client asks for.
func (c *Client) ModelID() string { return c.Model }

// defaultHTTP is a client for streams: no overall timeout, because an answer
// may take minutes, but a short one for connecting and for the first byte.
func defaultHTTP() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   20 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   20 * time.Second,
			ResponseHeaderTimeout: 120 * time.Second,
			ExpectContinueTimeout: 2 * time.Second,
			MaxIdleConnsPerHost:   4,
			ForceAttemptHTTP2:     true,
		},
	}
}

// Stream performs the request with the provider's protocol.
func (c *Client) Stream(ctx context.Context, req Request, onDelta func(string)) (Result, error) {
	if c.Model == "" {
		return Result{}, fmt.Errorf("llm: 没有指定模型 ID")
	}
	// A key is not required by every endpoint — a local runtime has none —
	// so the client only omits it; deciding whether a provider is usable is
	// the settings' business.
	switch c.Kind {
	case Anthropic:
		return c.streamAnthropic(ctx, req, onDelta)
	case Gemini:
		return c.streamGemini(ctx, req, onDelta)
	default:
		return c.streamOpenAI(ctx, req, onDelta)
	}
}

// ---------------------------------------------------------------------------
// Transport helpers

func (c *Client) post(ctx context.Context, url string, header map[string]string, body any) (*http.Response, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("llm: 编码请求：%w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(b)))
	if err != nil {
		return nil, fmt.Errorf("llm: 构造请求：%w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream, application/json")
	httpReq.Header.Set("User-Agent", "cadence/1.0")
	for k, v := range header {
		if v != "" {
			httpReq.Header.Set(k, v)
		}
	}
	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, ErrCanceled
		}
		return nil, fmt.Errorf("llm: 无法连接 %s：%w", hostOf(url), err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
		return nil, &APIError{Provider: string(c.Kind), Status: resp.StatusCode, Message: apiMessage(raw)}
	}
	return resp, nil
}

// apiMessage digs the human sentence out of an error body, whatever shape the
// provider put it in.
func apiMessage(raw []byte) string {
	var outer struct {
		Error struct {
			Message string `json:"message"`
			Code    any    `json:"code"`
		} `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &outer); err == nil {
		if outer.Error.Message != "" {
			return outer.Error.Message
		}
		if outer.Message != "" {
			return outer.Message
		}
	}
	s := strings.TrimSpace(string(raw))
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

func hostOf(url string) string {
	if i := strings.Index(url, "://"); i >= 0 {
		rest := url[i+3:]
		if j := strings.IndexByte(rest, '/'); j >= 0 {
			return rest[:j]
		}
		return rest
	}
	return url
}

// isStream reports whether the response is a stream of events rather than one
// JSON object: some compatible endpoints ignore stream=true.
func isStream(resp *http.Response) bool {
	return strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "event-stream")
}

func readAll(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, fmt.Errorf("llm: 读取响应：%w", err)
	}
	return raw, nil
}

func decodeBody(resp *http.Response, v any) error {
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return fmt.Errorf("llm: 读取响应：%w", err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		s := strings.TrimSpace(string(raw))
		if len(s) > 200 {
			s = s[:200] + "…"
		}
		return fmt.Errorf("llm: 解析响应：%w（%s）", err, s)
	}
	return nil
}

// sseEvent is one server-sent event.
type sseEvent struct {
	Name string
	Data string
}

// readSSE calls fn for each event of a stream, joining multi-line data.
func readSSE(body io.Reader, fn func(sseEvent) error) error {
	br := newLineReader(body)
	var ev sseEvent
	flush := func() error {
		if strings.TrimSpace(ev.Data) == "" {
			ev = sseEvent{}
			return nil
		}
		err := fn(ev)
		ev = sseEvent{}
		return err
	}
	for {
		line, err := br.next()
		if err != nil && err != io.EOF {
			return err
		}
		if err == io.EOF {
			return flush()
		}
		switch {
		case line == "":
			if ferr := flush(); ferr != nil {
				return ferr
			}
		case strings.HasPrefix(line, ":"):
			// A comment, often a keep-alive.
		default:
			field, value, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			value = strings.TrimPrefix(value, " ")
			switch field {
			case "event":
				ev.Name = value
			case "data":
				if ev.Data != "" {
					ev.Data += "\n"
				}
				ev.Data += value
			}
		}
	}
}

// dataURL is how OpenAI takes an inline picture.
func dataURL(img Image) string {
	mime := img.MIME
	if mime == "" {
		mime = "image/png"
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(img.Data)
}

// clampMaxTokens keeps a request inside what a provider accepts.
func clampMaxTokens(n int, fallback int) int {
	if n <= 0 {
		n = fallback
	}
	if n > 8192 {
		return 8192
	}
	return n
}
