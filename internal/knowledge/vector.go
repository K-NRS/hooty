package knowledge

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
)

// VectorChannel integrates with vector databases for semantic search
type VectorChannel struct {
	name       string
	provider   string // pgvector, qdrant, chroma
	connection string
	collection string
	embedModel string
	embedURL   string // URL for embedding API

	db *sql.DB // for pgvector
}

func NewVectorChannel(cfg VectorChannelConfig) *VectorChannel {
	embedModel := cfg.EmbedModel
	if embedModel == "" {
		embedModel = "text-embedding-3-small"
	}
	return &VectorChannel{
		name:       cfg.Name,
		provider:   cfg.Provider,
		connection: cfg.Connection,
		collection: cfg.Collection,
		embedModel: embedModel,
		embedURL:   cfg.Options["embed_url"],
	}
}

func (c *VectorChannel) Name() string { return c.name }
func (c *VectorChannel) Type() string { return "vector" }

func (c *VectorChannel) Load(ctx context.Context) error {
	switch c.provider {
	case "pgvector":
		db, err := sql.Open("postgres", c.connection)
		if err != nil {
			return fmt.Errorf("connect to pgvector: %w", err)
		}
		c.db = db
		return nil

	case "qdrant", "chroma", "pinecone":
		// These are HTTP-based, no persistent connection needed
		return nil

	default:
		return fmt.Errorf("unsupported vector provider: %s", c.provider)
	}
}

func (c *VectorChannel) Search(ctx context.Context, query string, limit int) ([]Document, error) {
	switch c.provider {
	case "pgvector":
		return c.searchPgVector(ctx, query, limit)
	case "qdrant":
		return c.searchQdrant(ctx, query, limit)
	default:
		return nil, fmt.Errorf("unsupported vector provider: %s", c.provider)
	}
}

func (c *VectorChannel) searchPgVector(ctx context.Context, query string, limit int) ([]Document, error) {
	if c.db == nil {
		return nil, fmt.Errorf("pgvector not connected")
	}

	// Get embedding for query
	embedding, err := c.getEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get embedding: %w", err)
	}

	// Query pgvector using cosine similarity
	// Assumes table structure: id, content, title, metadata, embedding vector(1536)
	sql := fmt.Sprintf(`
		SELECT id, content, title, metadata, 1 - (embedding <=> $1) as score
		FROM %s
		ORDER BY embedding <=> $1
		LIMIT $2
	`, c.collection)

	rows, err := c.db.QueryContext(ctx, sql, embedding, limit)
	if err != nil {
		return nil, fmt.Errorf("query pgvector: %w", err)
	}
	defer rows.Close()

	var docs []Document
	for rows.Next() {
		var doc Document
		var metadata string
		if err := rows.Scan(&doc.ID, &doc.Content, &doc.Title, &metadata, &doc.Score); err != nil {
			continue
		}
		doc.Source = c.name
		json.Unmarshal([]byte(metadata), &doc.Metadata)
		docs = append(docs, doc)
	}

	return docs, nil
}

func (c *VectorChannel) searchQdrant(ctx context.Context, query string, limit int) ([]Document, error) {
	embedding, err := c.getEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get embedding: %w", err)
	}

	// Qdrant search request
	payload := map[string]interface{}{
		"vector":     embedding,
		"limit":      limit,
		"with_payload": true,
	}

	body, _ := json.Marshal(payload)
	url := fmt.Sprintf("%s/collections/%s/points/search", c.connection, c.collection)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Result []struct {
			ID      string          `json:"id"`
			Score   float64         `json:"score"`
			Payload json.RawMessage `json:"payload"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var docs []Document
	for _, r := range result.Result {
		var payload struct {
			Content  string            `json:"content"`
			Title    string            `json:"title"`
			Metadata map[string]string `json:"metadata"`
		}
		json.Unmarshal(r.Payload, &payload)

		docs = append(docs, Document{
			ID:       r.ID,
			Content:  payload.Content,
			Title:    payload.Title,
			Source:   c.name,
			Score:    r.Score,
			Metadata: payload.Metadata,
		})
	}

	return docs, nil
}

func (c *VectorChannel) getEmbedding(ctx context.Context, text string) ([]float64, error) {
	// Default to OpenAI embeddings API format
	embedURL := c.embedURL
	if embedURL == "" {
		embedURL = "https://api.openai.com/v1/embeddings"
	}

	payload := map[string]interface{}{
		"model": c.embedModel,
		"input": text,
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", embedURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	// Note: API key should be passed via config

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	return result.Data[0].Embedding, nil
}

func (c *VectorChannel) Close() error {
	if c.db != nil {
		return c.db.Close()
	}
	return nil
}
