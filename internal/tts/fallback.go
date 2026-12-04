package tts

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultAttemptTimeout = 10 * time.Second
	httpProviderTimeout   = 15 * time.Second
	httpUserAgent         = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) " +
		"AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36"
)

// Fallback tries providers in order and accepts the first usable response.
// Each attempt is bounded, so an unavailable first provider cannot block the
// others indefinitely.
type Fallback struct {
	Providers      []Synthesizer
	AttemptTimeout time.Duration
}

// NewFallback returns a provider chain with a short per-provider timeout.
func NewFallback(providers ...Synthesizer) *Fallback {
	filtered := make([]Synthesizer, 0, len(providers))
	for _, provider := range providers {
		if provider != nil {
			filtered = append(filtered, provider)
		}
	}
	return &Fallback{Providers: filtered, AttemptTimeout: defaultAttemptTimeout}
}

func (f *Fallback) Synthesize(ctx context.Context, text string) ([]byte, error) {
	if len(f.Providers) == 0 {
		return nil, errors.New("tts: no speech providers configured")
	}
	timeout := f.AttemptTimeout
	if timeout <= 0 {
		timeout = defaultAttemptTimeout
	}

	var errs []error
	for _, provider := range f.Providers {
		if err := ctx.Err(); err != nil {
			errs = append(errs, err)
			break
		}
		attemptCtx, cancel := context.WithTimeout(ctx, timeout)
		data, err := provider.Synthesize(attemptCtx, text)
		cancel()
		if err == nil {
			return data, nil
		}
		errs = append(errs, fmt.Errorf("%s: %w", synthesizerName(provider), err))
	}
	return nil, fmt.Errorf("tts: all speech providers failed: %w", errors.Join(errs...))
}

func (f *Fallback) CacheIdentity() string {
	identities := make([]string, 0, len(f.Providers))
	for _, provider := range f.Providers {
		identities = append(identities, synthesizerIdentity(provider))
	}
	return "fallback(" + strings.Join(identities, ",") + ")"
}

func synthesizerName(synth Synthesizer) string {
	if named, ok := synth.(interface{ Name() string }); ok {
		if name := strings.TrimSpace(named.Name()); name != "" {
			return name
		}
	}
	return fmt.Sprintf("%T", synth)
}

// HTTPProvider is a keyless Japanese TTS endpoint. It fetches MP3 audio over
// HTTPS and validates the response before exposing it to the cache.
type HTTPProvider struct {
	Provider  string
	Endpoint  string
	TextParam string
	Params    url.Values
	Client    *http.Client
	UserAgent string
	Referer   string
}

// NewBaidu returns Baidu Translate's Japanese speech endpoint.
func NewBaidu() *HTTPProvider {
	return &HTTPProvider{
		Provider:  "baidu",
		Endpoint:  "https://fanyi.baidu.com/gettts",
		TextParam: "text",
		Params: url.Values{
			"lan":    {"jp"},
			"spd":    {"3"},
			"source": {"web"},
		},
		UserAgent: httpUserAgent,
		Referer:   "https://fanyi.baidu.com/",
	}
}

// NewGoogle returns Google Translate's Japanese speech endpoint.
func NewGoogle() *HTTPProvider {
	return &HTTPProvider{
		Provider:  "google",
		Endpoint:  "https://translate.googleapis.com/translate_tts",
		TextParam: "q",
		Params: url.Values{
			"client": {"gtx"},
			"ie":     {"UTF-8"},
			"tl":     {"ja"},
		},
		UserAgent: httpUserAgent,
	}
}

func (p *HTTPProvider) Name() string { return p.Provider }

func (p *HTTPProvider) CacheIdentity() string {
	return p.Provider + "?" + p.Params.Encode()
}

func (p *HTTPProvider) Synthesize(ctx context.Context, text string) ([]byte, error) {
	text, err := Normalize(text)
	if err != nil {
		return nil, err
	}
	requestURL, err := p.requestURL(text)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, httpProviderTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("tts: %s request: %w", p.Provider, err)
	}
	userAgent := p.UserAgent
	if userAgent == "" {
		userAgent = httpUserAgent
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "audio/mpeg,audio/*;q=0.9,*/*;q=0.1")
	if p.Referer != "" {
		req.Header.Set("Referer", p.Referer)
	}

	client := p.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tts: %s request: %w", p.Provider, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("tts: %s returned HTTP %s", p.Provider, resp.Status)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAudioBytes+1))
	if err != nil {
		return nil, fmt.Errorf("tts: %s response: %w", p.Provider, err)
	}
	if len(data) > maxAudioBytes {
		return nil, fmt.Errorf("tts: %s response is too large", p.Provider)
	}
	if len(data) == 0 || !looksLikeMP3(data) {
		return nil, fmt.Errorf("tts: %s returned no MP3 audio", p.Provider)
	}
	return data, nil
}

func (p *HTTPProvider) requestURL(text string) (string, error) {
	if p.Provider == "" {
		return "", errors.New("tts: HTTP provider has no name")
	}
	if p.Endpoint == "" {
		return "", fmt.Errorf("tts: %s has no endpoint", p.Provider)
	}
	if p.TextParam == "" {
		return "", fmt.Errorf("tts: %s has no text parameter", p.Provider)
	}
	endpoint, err := url.Parse(p.Endpoint)
	if err != nil {
		return "", fmt.Errorf("tts: %s endpoint: %w", p.Provider, err)
	}
	query := endpoint.Query()
	for key, values := range p.Params {
		for _, value := range values {
			query.Add(key, value)
		}
	}
	query.Set(p.TextParam, text)
	endpoint.RawQuery = query.Encode()
	return endpoint.String(), nil
}
