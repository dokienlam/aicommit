package main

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

type Provider interface {
	Name() string
	Generate(ctx context.Context, prompt string) ([]string, error)
}

func NewProvider(cfg *Config) (Provider, error) {
	switch strings.ToLower(cfg.Provider) {
	case "", "anthropic", "claude":
		return &AnthropicProvider{Model: orDefault(cfg.Model, "claude-sonnet-4-5"), APIKey: pickKey(cfg.APIKey, "ANTHROPIC_API_KEY")}, nil
	case "openai", "gpt":
		return &OpenAIProvider{Model: orDefault(cfg.Model, "gpt-4o-mini"), APIKey: pickKey(cfg.APIKey, "OPENAI_API_KEY"), BaseURL: orDefault(cfg.BaseURL, "https://api.openai.com/v1")}, nil
	case "gemini", "google":
		return &GeminiProvider{Model: orDefault(cfg.Model, "gemini-2.0-flash"), APIKey: pickKey(cfg.APIKey, "GEMINI_API_KEY")}, nil
	case "ollama", "local":
		return &OllamaProvider{Model: orDefault(cfg.Model, "llama3.2"), BaseURL: orDefault(cfg.BaseURL, "http://localhost:11434")}, nil
	default:
		return nil, fmt.Errorf("unknown provider %q (use: anthropic, openai, gemini, ollama)", cfg.Provider)
	}
}

func orDefault(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

func pickKey(configKey, envVar string) string {
	if configKey != "" {
		return configKey
	}
	return os.Getenv(envVar)
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 60 * time.Second}
}

func extractJSONArray(content string) ([]string, error) {
	content = strings.TrimSpace(content)
	if i := strings.Index(content, "```"); i >= 0 {
		rest := content[i+3:]
		if nl := strings.Index(rest, "\n"); nl >= 0 {
			rest = rest[nl+1:]
		}
		if end := strings.Index(rest, "```"); end >= 0 {
			content = strings.TrimSpace(rest[:end])
		}
	}

	var obj struct {
		Suggestions []string `json:"suggestions"`
	}
	if err := json.Unmarshal([]byte(content), &obj); err == nil && len(obj.Suggestions) > 0 {
		return obj.Suggestions, nil
	}
	var arr []string
	if err := json.Unmarshal([]byte(content), &arr); err == nil && len(arr) > 0 {
		return arr, nil
	}

	if start := strings.Index(content, "["); start >= 0 {
		if end := strings.LastIndex(content, "]"); end > start {
			fragment := content[start : end+1]
			if err := json.Unmarshal([]byte(fragment), &arr); err == nil && len(arr) > 0 {
				return arr, nil
			}
		}
	}
	if start := strings.Index(content, "{"); start >= 0 {
		if end := strings.LastIndex(content, "}"); end > start {
			fragment := content[start : end+1]
			if err := json.Unmarshal([]byte(fragment), &obj); err == nil && len(obj.Suggestions) > 0 {
				return obj.Suggestions, nil
			}
		}
	}

	return nil, fmt.Errorf("could not parse suggestions from response: %s", truncate(content, 200))
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

// ─── Anthropic ─────────────────────────────────────────────────────────────

type AnthropicProvider struct {
	Model  string
	APIKey string
}

func (p *AnthropicProvider) Name() string { return "anthropic" }

func (p *AnthropicProvider) Generate(ctx context.Context, prompt string) ([]string, error) {
	if p.APIKey == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY is not set (or use --provider with another provider)")
	}
	body := map[string]any{
		"model":      p.Model,
		"max_tokens": 1024,
		"messages":   []map[string]string{{"role": "user", "content": prompt}},
	}
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("anthropic: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("anthropic API %d: %s", resp.StatusCode, truncate(string(respBody), 500))
	}
	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("anthropic decode: %w", err)
	}
	for _, c := range parsed.Content {
		if c.Type == "text" {
			return extractJSONArray(c.Text)
		}
	}
	return nil, fmt.Errorf("anthropic returned no text content")
}

// ─── OpenAI ────────────────────────────────────────────────────────────────

type OpenAIProvider struct {
	Model   string
	APIKey  string
	BaseURL string
}

func (p *OpenAIProvider) Name() string { return "openai" }

func (p *OpenAIProvider) Generate(ctx context.Context, prompt string) ([]string, error) {
	if p.APIKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY is not set")
	}
	body := map[string]any{
		"model":           p.Model,
		"messages":        []map[string]string{{"role": "user", "content": prompt}},
		"response_format": map[string]string{"type": "json_object"},
	}
	raw, _ := json.Marshal(body)
	url := strings.TrimRight(p.BaseURL, "/") + "/chat/completions"
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.APIKey)

	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("openai: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("openai API %d: %s", resp.StatusCode, truncate(string(respBody), 500))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("openai decode: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("openai returned no choices")
	}
	return extractJSONArray(parsed.Choices[0].Message.Content)
}

// ─── Gemini ────────────────────────────────────────────────────────────────

type GeminiProvider struct {
	Model  string
	APIKey string
}

func (p *GeminiProvider) Name() string { return "gemini" }

func (p *GeminiProvider) Generate(ctx context.Context, prompt string) ([]string, error) {
	if p.APIKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY is not set")
	}
	body := map[string]any{
		"contents": []map[string]any{{
			"parts": []map[string]any{{"text": prompt}},
		}},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
		},
	}
	raw, _ := json.Marshal(body)
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", p.Model, p.APIKey)
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("gemini: %w", err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gemini API %d: %s", resp.StatusCode, truncate(string(respBody), 500))
	}
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("gemini decode: %w", err)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("gemini returned no content")
	}
	return extractJSONArray(parsed.Candidates[0].Content.Parts[0].Text)
}

// ─── Ollama ────────────────────────────────────────────────────────────────

type OllamaProvider struct {
	Model   string
	BaseURL string
}

func (p *OllamaProvider) Name() string { return "ollama" }

func (p *OllamaProvider) Generate(ctx context.Context, prompt string) ([]string, error) {
	body := map[string]any{
		"model":  p.Model,
		"prompt": prompt,
		"stream": false,
		"format": "json",
	}
	raw, _ := json.Marshal(body)
	url := strings.TrimRight(p.BaseURL, "/") + "/api/generate"
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("ollama (is it running on %s?): %w", p.BaseURL, err)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("ollama API %d: %s", resp.StatusCode, truncate(string(respBody), 500))
	}
	var parsed struct {
		Response string `json:"response"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, fmt.Errorf("ollama decode: %w", err)
	}
	return extractJSONArray(parsed.Response)
}
