package llm

import (
	"context"

	"github.com/servel-dev/hooty/internal/config"
)

// Message represents a chat message
type Message struct {
	Role    string `json:"role"` // system, user, assistant
	Content string `json:"content"`
}

// Provider is the interface for LLM providers
type Provider interface {
	Complete(ctx context.Context, messages []Message) (string, error)
}

// NewProvider creates the appropriate LLM provider based on config
func NewProvider(cfg config.LLMConfig) Provider {
	switch cfg.Provider {
	case "claude", "anthropic":
		return NewClaudeProvider(cfg)
	case "openai":
		return NewOpenAIProvider(cfg)
	case "openrouter":
		return NewOpenRouterProvider(cfg)
	case "ollama":
		return NewOllamaProvider(cfg)
	default:
		// Default to Claude
		return NewClaudeProvider(cfg)
	}
}
