package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/servel-dev/hooty/internal/config"
)

type OpenRouterProvider struct {
	apiKey      string
	model       string
	maxTokens   int
	temperature float64
	system      string
	siteURL     string
	siteName    string
}

func NewOpenRouterProvider(cfg config.LLMConfig) *OpenRouterProvider {
	model := cfg.Model
	if model == "" {
		model = "anthropic/claude-sonnet-4"
	}
	maxTokens := cfg.MaxTokens
	if maxTokens == 0 {
		maxTokens = 1024
	}
	return &OpenRouterProvider{
		apiKey:      cfg.APIKey,
		model:       model,
		maxTokens:   maxTokens,
		temperature: cfg.Temperature,
		system:      cfg.System,
		siteURL:     cfg.Extra["site_url"],
		siteName:    cfg.Extra["site_name"],
	}
}

func (p *OpenRouterProvider) Complete(ctx context.Context, messages []Message) (string, error) {
	var orMessages []map[string]string

	if p.system != "" {
		orMessages = append(orMessages, map[string]string{
			"role":    "system",
			"content": p.system,
		})
	}

	for _, m := range messages {
		orMessages = append(orMessages, map[string]string{
			"role":    m.Role,
			"content": m.Content,
		})
	}

	payload := map[string]interface{}{
		"model":       p.model,
		"max_tokens":  p.maxTokens,
		"temperature": p.temperature,
		"messages":    orMessages,
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	if p.siteURL != "" {
		req.Header.Set("HTTP-Referer", p.siteURL)
	}
	if p.siteName != "" {
		req.Header.Set("X-Title", p.siteName)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errResp)
		return "", fmt.Errorf("openrouter API error %d: %v", resp.StatusCode, errResp)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("empty response from OpenRouter")
	}

	return result.Choices[0].Message.Content, nil
}
