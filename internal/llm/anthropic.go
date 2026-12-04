package llm

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// anthropicVersion is the Messages API date the request is written against.
const anthropicVersion = "2023-06-01"

func (c *Client) anthropicBody(req Request) map[string]any {
	msgs := make([]map[string]any, 0, len(req.Messages))
	for _, m := range req.Messages {
		role := "user"
		if m.Role == RoleAssistant {
			role = "assistant"
		}
		parts := make([]map[string]any, 0, len(m.Images)+1)
		if strings.TrimSpace(m.Text) != "" {
			parts = append(parts, map[string]any{"type": "text", "text": m.Text})
		}
		for _, img := range m.Images {
			mime := img.MIME
			if mime == "" {
				mime = "image/png"
			}
			parts = append(parts, map[string]any{
				"type": "image",
				"source": map[string]any{
					"type":       "base64",
					"media_type": mime,
					"data":       base64.StdEncoding.EncodeToString(img.Data),
				},
			})
		}
		msgs = append(msgs, map[string]any{"role": role, "content": parts})
	}
	body := map[string]any{
		"model":      c.Model,
		"max_tokens": clampMaxTokens(req.MaxTokens, 1600),
		"messages":   msgs,
		"stream":     true,
	}
	if s := strings.TrimSpace(req.System); s != "" {
		body["system"] = s
	}
	if req.Temperature > 0 && req.Temperature <= 1 {
		body["temperature"] = req.Temperature
	}
	return body
}

func (c *Client) anthropicHeader() map[string]string {
	h := map[string]string{"anthropic-version": anthropicVersion}
	if c.Key != "" {
		h["x-api-key"] = strings.TrimSpace(c.Key)
	}
	return h
}

func (c *Client) streamAnthropic(ctx context.Context, req Request, onDelta func(string)) (Result, error) {
	resp, err := c.post(ctx, c.BaseURL+"/v1/messages", c.anthropicHeader(), c.anthropicBody(req))
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	if !isStream(resp) {
		return c.readAnthropic(resp)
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
		var e struct {
			Type  string `json:"type"`
			Delta struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"delta"`
			Message *struct {
				Usage struct {
					InputTokens  int `json:"input_tokens"`
					OutputTokens int `json:"output_tokens"`
				} `json:"usage"`
			} `json:"message"`
			Usage *struct {
				OutputTokens int `json:"output_tokens"`
			} `json:"usage"`
			Error *struct {
				Type    string `json:"type"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &e); err != nil {
			return nil
		}
		if e.Type == "" {
			e.Type = ev.Name
		}
		switch e.Type {
		case "error":
			if e.Error != nil {
				return &APIError{Provider: "anthropic", Status: 200, Message: e.Error.Message}
			}
			return &APIError{Provider: "anthropic", Status: 200, Message: data}
		case "message_start":
			if e.Message != nil {
				usage.In = e.Message.Usage.InputTokens
				usage.Out = e.Message.Usage.OutputTokens
			}
		case "content_block_delta":
			if e.Delta.Text == "" {
				return nil
			}
			b.WriteString(e.Delta.Text)
			if onDelta != nil {
				onDelta(e.Delta.Text)
			}
		case "message_delta":
			if e.Usage != nil {
				usage.Out = e.Usage.OutputTokens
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

func (c *Client) readAnthropic(resp *http.Response) (Result, error) {
	var body struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := decodeBody(resp, &body); err != nil {
		return Result{}, err
	}
	var b strings.Builder
	for _, part := range body.Content {
		b.WriteString(part.Text)
	}
	if strings.TrimSpace(b.String()) == "" {
		return Result{}, ErrEmpty
	}
	return Result{
		Text:  b.String(),
		Usage: Usage{In: body.Usage.InputTokens, Out: body.Usage.OutputTokens},
		Model: c.Model,
	}, nil
}
