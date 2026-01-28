package knowledge

import "context"

// Document represents a piece of knowledge
type Document struct {
	ID       string            `json:"id"`
	Content  string            `json:"content"`
	Source   string            `json:"source"`   // channel name
	Title    string            `json:"title"`    // optional title
	URL      string            `json:"url"`      // source URL if applicable
	Metadata map[string]string `json:"metadata"` // extra metadata
	Score    float64           `json:"score"`    // relevance score (for search results)
}

// Channel is the interface for knowledge sources
type Channel interface {
	// Name returns the channel identifier
	Name() string

	// Type returns the channel type (file, url, vector, api)
	Type() string

	// Search finds relevant documents for a query
	Search(ctx context.Context, query string, limit int) ([]Document, error)

	// Load initializes or refreshes the channel's data
	Load(ctx context.Context) error

	// Close releases any resources
	Close() error
}

// ChannelConfig is the base configuration for all channels
type ChannelConfig struct {
	Type    string            `yaml:"type"`    // file, url, vector, api
	Name    string            `yaml:"name"`    // unique identifier
	Enabled bool              `yaml:"enabled"` // default true
	Options map[string]string `yaml:"options"` // type-specific options
}

// FileChannelConfig for file-based knowledge
type FileChannelConfig struct {
	ChannelConfig `yaml:",inline"`
	Path          string   `yaml:"path"`       // directory or file path
	Extensions    []string `yaml:"extensions"` // allowed extensions [".md", ".txt"]
	Recursive     bool     `yaml:"recursive"`  // scan subdirectories
}

// URLChannelConfig for URL-based knowledge
type URLChannelConfig struct {
	ChannelConfig   `yaml:",inline"`
	URLs            []string `yaml:"urls"`             // URLs to fetch
	RefreshInterval string   `yaml:"refresh_interval"` // how often to refresh (e.g., "24h")
	FollowLinks     bool     `yaml:"follow_links"`     // crawl linked pages
	MaxDepth        int      `yaml:"max_depth"`        // max crawl depth
}

// VectorChannelConfig for vector store integration
type VectorChannelConfig struct {
	ChannelConfig `yaml:",inline"`
	Provider      string `yaml:"provider"`   // pgvector, qdrant, chroma, pinecone
	Connection    string `yaml:"connection"` // connection string
	Collection    string `yaml:"collection"` // collection/table name
	EmbedModel    string `yaml:"embed_model"` // embedding model to use
}

// APIChannelConfig for external API knowledge sources
type APIChannelConfig struct {
	ChannelConfig `yaml:",inline"`
	Endpoint      string            `yaml:"endpoint"`
	Method        string            `yaml:"method"` // GET, POST
	Headers       map[string]string `yaml:"headers"`
	QueryParam    string            `yaml:"query_param"` // parameter name for search query
}
