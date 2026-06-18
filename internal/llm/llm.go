// Package llm provides an optional, dependency-free client for drafting a
// concrete dependency replacement with an LLM.
//
// It is entirely optional: dep-regret's core analysis and the agent-ready inline
// prompt work with no API key. When a provider is configured (Anthropic,
// OpenAI, or a local Ollama), `dep-regret inline --apply` can ask it to write
// the actual replacement code for you.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Provider is a minimal text-completion backend.
type Provider interface {
	Name() string
	Model() string
	Complete(ctx context.Context, system, user string) (string, error)
}

// Detect returns the first configured provider, or nil if none is available.
// It performs no network calls — selection is purely from the environment.
//
// Override the auto-selection with DEP_REGRET_PROVIDER (anthropic|openai|ollama)
// and the model with DEP_REGRET_MODEL.
func Detect() Provider {
	httpc := &http.Client{Timeout: 60 * time.Second}
	switch strings.ToLower(os.Getenv("DEP_REGRET_PROVIDER")) {
	case "anthropic":
		return &anthropic{key: os.Getenv("ANTHROPIC_API_KEY"), model: envModel("claude-sonnet-4-6"), http: httpc}
	case "openai":
		return &openai{key: os.Getenv("OPENAI_API_KEY"), model: envModel("gpt-4o-mini"), http: httpc}
	case "ollama":
		return &ollama{host: ollamaHost(), model: envModel("llama3.1"), http: httpc}
	}
	if k := os.Getenv("ANTHROPIC_API_KEY"); k != "" {
		return &anthropic{key: k, model: envModel("claude-sonnet-4-6"), http: httpc}
	}
	if k := os.Getenv("OPENAI_API_KEY"); k != "" {
		return &openai{key: k, model: envModel("gpt-4o-mini"), http: httpc}
	}
	if h := os.Getenv("OLLAMA_HOST"); h != "" {
		return &ollama{host: ollamaHost(), model: envModel("llama3.1"), http: httpc}
	}
	return nil
}

func envModel(def string) string {
	if m := os.Getenv("DEP_REGRET_MODEL"); m != "" {
		return m
	}
	return def
}

func ollamaHost() string {
	if h := os.Getenv("OLLAMA_HOST"); h != "" {
		if !strings.HasPrefix(h, "http") {
			return "http://" + h
		}
		return h
	}
	return "http://localhost:11434"
}

func postJSON(ctx context.Context, httpc *http.Client, url string, headers map[string]string, payload any) ([]byte, error) {
	buf, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(buf))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", resp.Status, snippet(body))
	}
	return body, nil
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

// --- Anthropic ---

type anthropic struct {
	key   string
	model string
	http  *http.Client
}

func (a *anthropic) Name() string  { return "anthropic" }
func (a *anthropic) Model() string { return a.model }

func (a *anthropic) Complete(ctx context.Context, system, user string) (string, error) {
	if a.key == "" {
		return "", fmt.Errorf("ANTHROPIC_API_KEY is not set")
	}
	payload := map[string]any{
		"model":      a.model,
		"max_tokens": 1500,
		"system":     system,
		"messages":   []map[string]string{{"role": "user", "content": user}},
	}
	body, err := postJSON(ctx, a.http, "https://api.anthropic.com/v1/messages", map[string]string{
		"x-api-key":         a.key,
		"anthropic-version": "2023-06-01",
	}, payload)
	if err != nil {
		return "", err
	}
	var out struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, c := range out.Content {
		sb.WriteString(c.Text)
	}
	return strings.TrimSpace(sb.String()), nil
}

// --- OpenAI ---

type openai struct {
	key   string
	model string
	http  *http.Client
}

func (o *openai) Name() string  { return "openai" }
func (o *openai) Model() string { return o.model }

func (o *openai) Complete(ctx context.Context, system, user string) (string, error) {
	if o.key == "" {
		return "", fmt.Errorf("OPENAI_API_KEY is not set")
	}
	payload := map[string]any{
		"model": o.model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
	}
	body, err := postJSON(ctx, o.http, "https://api.openai.com/v1/chat/completions", map[string]string{
		"Authorization": "Bearer " + o.key,
	}, payload)
	if err != nil {
		return "", err
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("openai: empty response")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}

// --- Ollama (local) ---

type ollama struct {
	host  string
	model string
	http  *http.Client
}

func (o *ollama) Name() string  { return "ollama" }
func (o *ollama) Model() string { return o.model }

func (o *ollama) Complete(ctx context.Context, system, user string) (string, error) {
	payload := map[string]any{
		"model":  o.model,
		"stream": false,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
	}
	body, err := postJSON(ctx, o.http, strings.TrimRight(o.host, "/")+"/api/chat", nil, payload)
	if err != nil {
		return "", err
	}
	var out struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Message.Content), nil
}
