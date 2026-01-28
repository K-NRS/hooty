package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/servel-dev/hooty/internal/api"
	"github.com/servel-dev/hooty/internal/config"
	"github.com/spf13/cobra"
)

var cfgFile string

func main() {
	rootCmd := &cobra.Command{
		Use:   "hooty",
		Short: "AI companion for Chatwoot",
		Long:  "Hooty is an AI-powered assistant that integrates with Chatwoot to handle customer conversations.",
	}

	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the webhook server",
		RunE:  runServe,
	}

	serveCmd.Flags().StringVarP(&cfgFile, "config", "c", "config.yaml", "config file path")

	rootCmd.AddCommand(serveCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runServe(cmd *cobra.Command, args []string) error {
	var cfg *config.Config
	var err error

	// Try to load config file, fall back to environment variables
	if cfgFile != "" {
		if _, statErr := os.Stat(cfgFile); statErr == nil {
			cfg, err = config.Load(cfgFile)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}
			slog.Info("loaded config from file", "path", cfgFile)
		}
	}

	// No config file found, use environment variables
	if cfg == nil {
		cfg = config.LoadFromEnv()
		slog.Info("loaded config from environment")
	}

	// Validate required fields
	if cfg.Chatwoot.URL == "" {
		return fmt.Errorf("CHATWOOT_URL is required")
	}
	if cfg.Chatwoot.APIKey == "" {
		return fmt.Errorf("CHATWOOT_API_KEY is required")
	}
	if cfg.LLM.APIKey == "" {
		return fmt.Errorf("LLM_API_KEY is required")
	}

	slog.Info("starting hooty",
		"port", cfg.Server.Port,
		"chatwoot", cfg.Chatwoot.URL,
		"llm_provider", cfg.LLM.Provider,
	)

	srv := api.NewServer(cfg)
	return srv.Start()
}
