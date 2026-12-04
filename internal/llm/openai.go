package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// errStopStream ends a stream early, when the provider says it is done.
var errStopStream = errors.New("llm: stream done")

// openAIBody is the chat completions request. OpenAI, DeepSeek, OpenRouter,
// and most local runtimes read this shape.
func (c *Client) openAIBody(req Request, withUsage bool) map[string]any {
	msgs := make([]map[string]any, 0, len(req.Messages)+1)
	if s := strings.TrimSpace(req.System); s != "" {
		msgs = append(msgs, map[string]any{"role": "system", "content": s})
	}
	for _, m := range req.Messages {
		role := string(m.Role)
		if role == "" {
			role = "user"
		}
		msgs = append(msgs, map[string]any{"role": role, "content": openAIContent(m)})
	}
	body := map[string]any{
		"model":    c.Model,
		"messages": msgs,
		"stream":   true,
	}
	if withUsage {
		// Not every compatible endpoint knows this field; openAIPost
		// retries without it if the first attempt is refused.
		body["stream_options"] = map[string]any{"include_usage": true}
	}
	if req.MaxTokens > 0 {
		body["max_tokens"] = req.MaxTokens
	}
	if req.Temperature > 0 {
		body["temperature"] = req.Temperature
	}
	if req.JSON {
		body["response_format"] = map[string]any{"type": "json_object"}
	}
	return body
}

// openAIContent is a string for a text message, and the multimodal array when
// pictures ride along.
func openAIContent(m Message) any {
	if len(m.Images) == 0 {
		return m.Text
	}
	parts := make([]map[string]any, 0, len(m.Images)+1)
	if strings.TrimSpace(m.Text) != "" {
		parts = append(parts, map[string]any{"type": "text", "text": m.Text})
	}
	for _, img := range m.Images {
		parts = append(parts, map[string]any{
			"type":      "image_url",
			"image_url": map[string]any{"url": dataURL(img)},
		})
	}
	return parts
}

func (c *Client) openAIHeader() map[string]string {
	h := map[string]string{}
	if c.Key != "" {
		h["Authorization"] = "Bearer " + strings.TrimSpace(c.Key)
	}
	return h
}

// openAIPost sends the request, dropping stream_options once if the endpoint
// does not recognise it.
func (c *Client) openAIPost(ctx context.Context, req Request) (*http.Response, error) {
	url := c.BaseURL + "/chat/completions"
	resp, err := c.post(ctx, url, c.openAIHeader(), c.openAIBody(req, true))
	if err == nil {
		return resp, nil
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.Status == 400 && strings.Contains(strings.ToLower(apiErr.Message), "stream_options") {
		return c.post(ctx, url, c.openAIHeader(), c.openAIBody(req, false))
	}
	return nil, err
}

func (c *Client) streamOpenAI(ctx context.Context, req Request, onDelta func(string)) (Result, error) {
	resp, err := c.openAIPost(ctx, req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()

	if !isStream(resp) {
		return c.readOpenAI(resp)
	}

	var b strings.Builder
	var usage Usage
	err = readSSE(resp.Body, func(ev sseEvent) error {
		if err := ctx.Err(); err != nil {
			return ErrCanceled
		}
		data := strings.TrimSpace(ev.Data)
		if data == "" {
			return nil
		}
		if data == "[DONE]" {
			return errStopStream
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
			Usage *struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
			} `json:"usage"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return nil // a chunk this endpoint formats oddly is not fatal
		}
		if chunk.Error != nil && chunk.Error.Message != "" {
			return &APIError{Provider: string(c.Kind), Status: 200, Message: chunk.Error.Message}
		}
		if chunk.Usage != nil {
			usage = Usage{In: chunk.Usage.PromptTokens, Out: chunk.Usage.CompletionTokens}
		}
		for _, ch := range chunk.Choices {
			if ch.Delta.Content == "" {
				continue
			}
			b.WriteString(ch.Delta.Content)
			if onDelta != nil {
				onDelta(ch.Delta.Content)
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, errStopStream) {
		return Result{}, err
	}
	if strings.TrimSpace(b.String()) == "" {
		return Result{}, ErrEmpty
	}
	return Result{Text: b.String(), Usage: usage, Model: c.Model}, nil
}

// readOpenAI parses a whole completion, for endpoints that answer a stream
// request with one JSON object.
func (c *Client) readOpenAI(resp *http.Response) (Result, error) {
	var body struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			Text string `json:"text"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := decodeBody(resp, &body); err != nil {
		return Result{}, err
	}
	var b strings.Builder
	for _, ch := range body.Choices {
		b.WriteString(ch.Message.Content)
		b.WriteString(ch.Text)
	}
	if strings.TrimSpace(b.String()) == "" {
		return Result{}, ErrEmpty
	}
	return Result{
		Text:  b.String(),
		Usage: Usage{In: body.Usage.PromptTokens, Out: body.Usage.CompletionTokens},
		Model: c.Model,
	}, nil
}
