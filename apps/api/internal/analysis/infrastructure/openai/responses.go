// Package openai implements the shared Responses API protocol for OpenAI and OpenRouter.
package openai

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/po-sostavu/app/apps/api/internal/analysis/application/command"
	"github.com/po-sostavu/app/apps/api/internal/platform/config"
	tracking "github.com/po-sostavu/app/apps/api/internal/tracking/application"
)

const maxResponse = 512 << 10

type Client struct {
	http                        *http.Client
	endpoint, key, vision, text string
}

func New(cfg config.AI) *Client {
	base := strings.TrimSuffix(strings.TrimRight(cfg.BaseURL, "/"), "/responses")
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxConnsPerHost = 2
	transport.MaxIdleConnsPerHost = 2
	transport.MaxResponseHeaderBytes = 32 << 10
	return &Client{
		http:     &http.Client{Transport: transport, Timeout: 32 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		endpoint: base + "/responses", key: cfg.APIKey, vision: cfg.OCRModel, text: cfg.AnalysisModel,
	}
}

type object map[string]any

func fields(values object) object {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return object{"type": "object", "properties": values, "required": keys, "additionalProperties": false}
}
func choice(names ...string) object { return object{"type": "string", "enum": names} }
func str() object                   { return object{"type": "string"} }

type prompt struct {
	stage              tracking.Stage
	name, instructions string
	content            []object
	schema             object
	tokens             int
}

func (c *Client) body(p prompt) ([]byte, error) {
	model := c.text
	if p.stage == tracking.OCR {
		model = c.vision
	}
	return json.Marshal(object{
		"model": model, "store": false, "max_output_tokens": p.tokens,
		"reasoning":    object{"effort": "none"},
		"instructions": p.instructions,
		"input":        []object{{"role": "user", "content": p.content}},
		"text":         object{"format": object{"type": "json_schema", "name": p.name, "strict": true, "schema": p.schema}},
	}, json.Deterministic(true))
}

type envelope struct {
	Status string `json:"status"`
	Output []struct {
		Type    string `json:"type"`
		Status  string `json:"status"`
		Role    string `json:"role"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"output"`
	Usage *struct {
		Input   *int `json:"input_tokens"`
		Output  *int `json:"output_tokens"`
		Details struct {
			Cached int `json:"cached_tokens"`
		} `json:"input_tokens_details"`
	} `json:"usage"`
}

func (e envelope) extract() (string, error) {
	if e.Status == "incomplete" {
		return "", command.ErrIncomplete
	}
	if e.Status != "completed" {
		return "", command.ErrInvalidOutput
	}
	var result string
	for _, out := range e.Output {
		if out.Type == "reasoning" {
			continue
		}
		if out.Type != "message" || out.Role != "assistant" || out.Status != "completed" || len(out.Content) != 1 || result != "" {
			return "", command.ErrInvalidOutput
		}
		part := out.Content[0]
		if part.Type == "refusal" {
			return "", command.ErrRefused
		}
		if part.Type != "output_text" || part.Text == "" {
			return "", command.ErrInvalidOutput
		}
		result = part.Text
	}
	if result == "" {
		return "", command.ErrInvalidOutput
	}
	return result, nil
}

// No redirects, retries, tool calls or logging of provider output.
func (c *Client) run(ctx context.Context, p prompt, parse func([]byte) error) (err error) {
	if c.key == "" {
		return command.ErrUnavailable
	}
	body, err := c.body(p)
	if err != nil {
		return command.ErrInvalidOutput
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil || req.URL.Scheme != "https" {
		return command.ErrUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Content-Type", "application/json")
	req.GetBody = nil

	start := time.Now()
	usage := tracking.Resources{Stage: p.stage}
	defer func() {
		usage.Outcome = command.ProviderOutcome(err)
		usage.Milliseconds = time.Since(start).Milliseconds()
		tracking.Record(ctx, usage)
	}()
	res, err := c.http.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return context.DeadlineExceeded
		}
		return command.ErrInterrupted
	}
	defer func() { _ = res.Body.Close() }()
	switch {
	case res.StatusCode == http.StatusTooManyRequests:
		return command.ErrThrottled
	case res.StatusCode == http.StatusRequestTimeout || res.StatusCode >= 500:
		return command.ErrInterrupted
	case res.StatusCode != http.StatusOK:
		return command.ErrUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	if err != nil {
		return command.ErrInterrupted
	}
	var e envelope
	if len(raw) > maxResponse || json.Unmarshal(raw, &e) != nil {
		return command.ErrInvalidOutput
	}
	if u := e.Usage; u != nil && u.Input != nil && u.Output != nil && *u.Input >= u.Details.Cached && u.Details.Cached >= 0 && *u.Output >= 0 {
		usage.TokensKnown = true
		usage.InputTokens = *u.Input
		usage.CachedInputTokens = u.Details.Cached
		usage.OutputTokens = *u.Output
	}
	text, err := e.extract()
	if err != nil {
		return err
	}
	return parse([]byte(text))
}
