package api

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/servel-dev/hooty/internal/chatwoot"
	"github.com/servel-dev/hooty/internal/config"
	"github.com/servel-dev/hooty/internal/handoff"
	"github.com/servel-dev/hooty/internal/knowledge"
	"github.com/servel-dev/hooty/internal/llm"
	"github.com/servel-dev/hooty/internal/memory"
)

type Server struct {
	cfg       *config.Config
	chatwoot  *chatwoot.Client
	llm       llm.Provider
	memory    *memory.Store
	handoff   *handoff.Detector
	knowledge *knowledge.Manager
}

func NewServer(cfg *config.Config) *Server {
	s := &Server{
		cfg:       cfg,
		chatwoot:  chatwoot.NewClient(cfg.Chatwoot),
		llm:       llm.NewProvider(cfg.LLM),
		memory:    memory.NewStore(),
		handoff:   handoff.NewDetector(cfg.Handoff),
		knowledge: knowledge.NewManager(),
	}

	// Initialize knowledge channels
	if cfg.Knowledge.Enabled {
		s.initKnowledgeChannels(cfg.Knowledge)
	}

	return s
}

func (s *Server) initKnowledgeChannels(cfg config.KnowledgeConfig) {
	for _, chCfg := range cfg.Channels {
		if !chCfg.Enabled && chCfg.Type != "" {
			// Default enabled=true if not explicitly set
			chCfg.Enabled = true
		}

		var ch knowledge.Channel
		switch chCfg.Type {
		case "file":
			ch = knowledge.NewFileChannel(knowledge.FileChannelConfig{
				ChannelConfig: knowledge.ChannelConfig{
					Type:    chCfg.Type,
					Name:    chCfg.Name,
					Enabled: chCfg.Enabled,
				},
				Path:       chCfg.Path,
				Extensions: chCfg.Extensions,
				Recursive:  chCfg.Recursive,
			})
		case "url":
			ch = knowledge.NewURLChannel(knowledge.URLChannelConfig{
				ChannelConfig: knowledge.ChannelConfig{
					Type:    chCfg.Type,
					Name:    chCfg.Name,
					Enabled: chCfg.Enabled,
				},
				URLs:            chCfg.URLs,
				RefreshInterval: chCfg.RefreshInterval,
				FollowLinks:     chCfg.FollowLinks,
				MaxDepth:        chCfg.MaxDepth,
			})
		case "vector":
			ch = knowledge.NewVectorChannel(knowledge.VectorChannelConfig{
				ChannelConfig: knowledge.ChannelConfig{
					Type:    chCfg.Type,
					Name:    chCfg.Name,
					Enabled: chCfg.Enabled,
					Options: chCfg.Options,
				},
				Provider:   chCfg.Provider,
				Connection: chCfg.Connection,
				Collection: chCfg.Collection,
				EmbedModel: chCfg.EmbedModel,
			})
		default:
			slog.Warn("unknown channel type", "type", chCfg.Type, "name", chCfg.Name)
			continue
		}

		s.knowledge.AddChannel(ch)
		slog.Info("registered knowledge channel", "name", chCfg.Name, "type", chCfg.Type)
	}

	// Load all channels
	if s.knowledge.ChannelCount() > 0 {
		go func() {
			if err := s.knowledge.LoadAll(context.Background()); err != nil {
				slog.Error("failed to load knowledge channels", "error", err)
			}
		}()
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("POST /webhook", s.handleWebhook)

	addr := fmt.Sprintf(":%d", s.cfg.Server.Port)
	slog.Info("server listening", "addr", addr)

	return http.ListenAndServe(addr, mux)
}
