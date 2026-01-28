package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Chatwoot  ChatwootConfig  `yaml:"chatwoot"`
	LLM       LLMConfig       `yaml:"llm"`
	Handoff   HandoffConfig   `yaml:"handoff"`
	Knowledge KnowledgeConfig `yaml:"knowledge"`
}

type KnowledgeConfig struct {
	Enabled     bool              `yaml:"enabled"`
	MaxDocs     int               `yaml:"max_docs"`     // max docs to include in context
	MaxChars    int               `yaml:"max_chars"`    // max chars for knowledge context
	Channels    []ChannelConfig   `yaml:"channels"`
}

type ChannelConfig struct {
	Type            string            `yaml:"type"`             // file, url, vector, api
	Name            string            `yaml:"name"`             // unique identifier
	Enabled         bool              `yaml:"enabled"`          // default true

	// File channel options
	Path            string            `yaml:"path"`             // directory or file path
	Extensions      []string          `yaml:"extensions"`       // [".md", ".txt"]
	Recursive       bool              `yaml:"recursive"`        // scan subdirectories

	// URL channel options
	URLs            []string          `yaml:"urls"`             // URLs to fetch
	RefreshInterval string            `yaml:"refresh_interval"` // e.g., "24h"
	FollowLinks     bool              `yaml:"follow_links"`     // crawl linked pages
	MaxDepth        int               `yaml:"max_depth"`        // max crawl depth

	// Vector channel options
	Provider        string            `yaml:"provider"`         // pgvector, qdrant, chroma
	Connection      string            `yaml:"connection"`       // connection string
	Collection      string            `yaml:"collection"`       // collection/table name
	EmbedModel      string            `yaml:"embed_model"`      // embedding model

	// Extra options
	Options         map[string]string `yaml:"options"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type ChatwootConfig struct {
	URL       string `yaml:"url"`
	APIKey    string `yaml:"api_key"`
	AccountID int    `yaml:"account_id"`
}

type LLMConfig struct {
	Provider    string            `yaml:"provider"` // claude, openai, openrouter, ollama
	Model       string            `yaml:"model"`
	APIKey      string            `yaml:"api_key"`
	BaseURL     string            `yaml:"base_url"` // for ollama or custom endpoints
	MaxTokens   int               `yaml:"max_tokens"`
	Temperature float64           `yaml:"temperature"`
	System      string            `yaml:"system"` // system prompt
	Extra       map[string]string `yaml:"extra"`  // provider-specific settings
}

type HandoffConfig struct {
	Enabled           bool     `yaml:"enabled"`
	ConfidenceThresh  float64  `yaml:"confidence_threshold"` // 0.0-1.0
	TriggerKeywords   []string `yaml:"trigger_keywords"`
	MaxAutoResponses  int      `yaml:"max_auto_responses"` // before forcing handoff
	HandoffMessage    string   `yaml:"handoff_message"`
	AssignToTeamID    int      `yaml:"assign_to_team_id"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		LLM: LLMConfig{
			Provider:    "claude",
			MaxTokens:   1024,
			Temperature: 0.7,
		},
		Handoff: HandoffConfig{
			Enabled:          true,
			ConfidenceThresh: 0.3,
			MaxAutoResponses: 10,
			HandoffMessage:   "Let me connect you with a human agent who can better assist you.",
		},
		Knowledge: KnowledgeConfig{
			Enabled:  true,
			MaxDocs:  5,
			MaxChars: 8000,
		},
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// Override with environment variables if set
	applyEnvOverrides(cfg)

	return cfg, nil
}

// LoadFromEnv creates config purely from environment variables (no file needed)
func LoadFromEnv() *Config {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		LLM: LLMConfig{
			Provider:    "claude",
			MaxTokens:   1024,
			Temperature: 0.7,
		},
		Handoff: HandoffConfig{
			Enabled:          true,
			ConfidenceThresh: 0.3,
			MaxAutoResponses: 10,
			HandoffMessage:   "Let me connect you with a human agent who can better assist you.",
		},
		Knowledge: KnowledgeConfig{
			Enabled:  true,
			MaxDocs:  5,
			MaxChars: 8000,
		},
	}

	applyEnvOverrides(cfg)
	return cfg
}

func applyEnvOverrides(cfg *Config) {
	// Server
	if v := os.Getenv("PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = port
		}
	}

	// Chatwoot
	if v := os.Getenv("CHATWOOT_URL"); v != "" {
		cfg.Chatwoot.URL = v
	}
	if v := os.Getenv("CHATWOOT_API_KEY"); v != "" {
		cfg.Chatwoot.APIKey = v
	}
	if v := os.Getenv("CHATWOOT_ACCOUNT_ID"); v != "" {
		if id, err := strconv.Atoi(v); err == nil {
			cfg.Chatwoot.AccountID = id
		}
	}

	// LLM
	if v := os.Getenv("LLM_PROVIDER"); v != "" {
		cfg.LLM.Provider = v
	}
	if v := os.Getenv("LLM_MODEL"); v != "" {
		cfg.LLM.Model = v
	}
	if v := os.Getenv("LLM_API_KEY"); v != "" {
		cfg.LLM.APIKey = v
	}
	if v := os.Getenv("LLM_BASE_URL"); v != "" {
		cfg.LLM.BaseURL = v
	}
	if v := os.Getenv("LLM_SYSTEM_PROMPT"); v != "" {
		cfg.LLM.System = v
	}
	if v := os.Getenv("LLM_MAX_TOKENS"); v != "" {
		if tokens, err := strconv.Atoi(v); err == nil {
			cfg.LLM.MaxTokens = tokens
		}
	}
	if v := os.Getenv("LLM_TEMPERATURE"); v != "" {
		if temp, err := strconv.ParseFloat(v, 64); err == nil {
			cfg.LLM.Temperature = temp
		}
	}

	// Handoff
	if v := os.Getenv("HANDOFF_ENABLED"); v != "" {
		cfg.Handoff.Enabled = v == "true" || v == "1"
	}
	if v := os.Getenv("HANDOFF_TEAM_ID"); v != "" {
		if id, err := strconv.Atoi(v); err == nil {
			cfg.Handoff.AssignToTeamID = id
		}
	}
	if v := os.Getenv("HANDOFF_MESSAGE"); v != "" {
		cfg.Handoff.HandoffMessage = v
	}
	if v := os.Getenv("MAX_AUTO_RESPONSES"); v != "" {
		if max, err := strconv.Atoi(v); err == nil {
			cfg.Handoff.MaxAutoResponses = max
		}
	}

	// Knowledge channels from env
	if v := os.Getenv("KNOWLEDGE_PATH"); v != "" {
		cfg.Knowledge.Channels = append(cfg.Knowledge.Channels, ChannelConfig{
			Type:       "file",
			Name:       "files",
			Enabled:    true,
			Path:       v,
			Extensions: []string{".md", ".txt"},
			Recursive:  true,
		})
	}
	if v := os.Getenv("KNOWLEDGE_URLS"); v != "" {
		urls := strings.Split(v, ",")
		for i := range urls {
			urls[i] = strings.TrimSpace(urls[i])
		}
		cfg.Knowledge.Channels = append(cfg.Knowledge.Channels, ChannelConfig{
			Type:            "url",
			Name:            "urls",
			Enabled:         true,
			URLs:            urls,
			RefreshInterval: "24h",
		})
	}
}
