package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/servel-dev/hooty/internal/config"
)

type OllamaProvider struct {
	baseURL     string
	model       string
	temperature float64
	system      string
}

func NewOllamaProvider(cfg config.LLMConfig) *OllamaProvider {
	model := cfg.Model
	if model == "" {
		model = "llama3.2"
	}
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	return &OllamaProvider{
		baseURL:     baseURL,
		model:       model,
		temperature: cfg.Temperature,
		system:      cfg.System,
	}
}

func (p *OllamaProvider) Complete(ctx context.Context, messages []Message) (string, error) {
	var ollamaMessages []map[string]string

	if p.system != "" {
		ollamaMessages = append(ollamaMessages, map[string]string{
			"role":    "system",
			"content": p.system,
		})
	}

	for _, m := range messages {
		ollamaMessages = append(ollamaMessages, map[string]string{
			"role":    m.Role,
			"content": m.Content,
		})
	}

	payload := map[string]interface{}{
		"model":    p.model,
		"messages": ollamaMessages,
		"stream":   false,
		"options": map[string]interface{}{
			"temperature": p.temperature,
		},
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errResp)
		return "", fmt.Errorf("ollama API error %d: %v", resp.StatusCode, errResp)
	}

	var result struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	return result.Message.Content, nil
}
