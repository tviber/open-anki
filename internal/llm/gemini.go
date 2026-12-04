package llm

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

func (c *Client) geminiBody(req Request) map[string]any {
	contents := make([]map[string]any, 0, len(req.Messages))
	for _, m := range req.Messages {
		role := "user"
		if m.Role == RoleAssistant {
			role = "model"
		}
		parts := make([]map[string]any, 0, len(m.Images)+1)
		if strings.TrimSpace(m.Text) != "" {
			parts = append(parts, map[string]any{"text": m.Text})
		}
		for _, img := range m.Images {
			mime := img.MIME
			if mime == "" {
				mime = "image/png"
			}
			parts = append(parts, map[string]any{
				"inlineData": map[string]any{
					"mimeType": mime,
					"data":     base64.StdEncoding.EncodeToString(img.Data),
				},
			})
		}
		contents = append(contents, map[string]any{"role": role, "parts": parts})
	}

	body := map[string]any{"contents": contents}
	if s := strings.TrimSpace(req.System); s != "" {
		body["systemInstruction"] = map[string]any{"parts": []map[string]any{{"text": s}}}
	}
	gen := map[string]any{}
	if req.MaxTokens > 0 {
		gen["maxOutputTokens"] = clampMaxTokens(req.MaxTokens, 1600)
	}
	if req.Temperature > 0 {
		gen["temperature"] = req.Temperature
	}
	if req.JSON {
		gen["responseMimeType"] = "application/json"
	}
	if len(gen) > 0 {
		body["generationConfig"] = gen
	}
	return body
}

func (c *Client) geminiURL() string {
	q := url.Values{}
	q.Set("alt", "sse")
	return c.BaseURL + "/v1beta/models/" + url.PathEscape(c.Model) + ":streamGenerateContent?" + q.Encode()
}

func (c *Client) geminiHeader() map[string]string {
	h := map[string]string{}
	if c.Key != "" {
		h["x-goog-api-key"] = strings.TrimSpace(c.Key)
	}
	return h
}

// geminiChunk is one GenerateContentResponse, streamed or not.
type geminiChunk struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
	} `json:"usageMetadata"`
	PromptFeedback struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (g geminiChunk) text() string {
	var b strings.Builder
	for _, cand := range g.Candidates {
		for _, part := range cand.Content.Parts {
			b.WriteString(part.Text)
		}
	}
	return b.String()
}

func (c *Client) streamGemini(ctx context.Context, req Request, onDelta func(string)) (Result, error) {
	resp, err := c.post(ctx, c.geminiURL(), c.geminiHeader(), c.geminiBody(req))
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	if !isStream(resp) {
		return c.readGemini(resp)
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
		var chunk geminiChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return nil
		}
		if chunk.Error != nil && chunk.Error.Message != "" {
			return &APIError{Provider: "gemini", Status: 200, Message: chunk.Error.Message}
		}
		if chunk.UsageMetadata.PromptTokenCount > 0 {
			usage.In = chunk.UsageMetadata.PromptTokenCount
		}
		if chunk.UsageMetadata.CandidatesTokenCount > 0 {
			usage.Out = chunk.UsageMetadata.CandidatesTokenCount
		}
		text := chunk.text()
		if text == "" {
			return nil
		}
		b.WriteString(text)
		if onDelta != nil {
			onDelta(text)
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

func (c *Client) readGemini(resp *http.Response) (Result, error) {
	raw, err := readAll(resp)
	if err != nil {
		return Result{}, err
	}
	// Without alt=sse the endpoint answers with an array of responses.
	var chunks []geminiChunk
	var b strings.Builder
	if err := json.Unmarshal(raw, &chunks); err == nil {
		for _, chunk := range chunks {
			if chunk.Error != nil && chunk.Error.Message != "" {
				return Result{}, &APIError{Provider: "gemini", Status: 200, Message: chunk.Error.Message}
			}
			b.WriteString(chunk.text())
		}
	} else {
		var one geminiChunk
		if err := json.Unmarshal(raw, &one); err != nil {
			return Result{}, errors.New("gemini: 解析响应失败")
		}
		if one.Error != nil && one.Error.Message != "" {
			return Result{}, &APIError{Provider: "gemini", Status: 200, Message: one.Error.Message}
		}
		if one.PromptFeedback.BlockReason != "" {
			return Result{}, &APIError{Provider: "gemini", Status: 200, Message: "请求被安全策略拒绝：" + one.PromptFeedback.BlockReason}
		}
		b.WriteString(one.text())
	}
	if strings.TrimSpace(b.String()) == "" {
		return Result{}, ErrEmpty
	}
	return Result{Text: b.String(), Model: c.Model}, nil
}
