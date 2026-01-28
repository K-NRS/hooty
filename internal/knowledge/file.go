package knowledge

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// FileChannel loads knowledge from local files
type FileChannel struct {
	name       string
	path       string
	extensions []string
	recursive  bool

	mu        sync.RWMutex
	documents []Document
}

func NewFileChannel(cfg FileChannelConfig) *FileChannel {
	extensions := cfg.Extensions
	if len(extensions) == 0 {
		extensions = []string{".md", ".txt"}
	}
	return &FileChannel{
		name:       cfg.Name,
		path:       cfg.Path,
		extensions: extensions,
		recursive:  cfg.Recursive,
	}
}

func (c *FileChannel) Name() string { return c.name }
func (c *FileChannel) Type() string { return "file" }

func (c *FileChannel) Load(ctx context.Context) error {
	var docs []Document

	err := filepath.WalkDir(c.path, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories (but walk into them if recursive)
		if d.IsDir() {
			if path != c.path && !c.recursive {
				return filepath.SkipDir
			}
			return nil
		}

		// Check extension
		ext := strings.ToLower(filepath.Ext(path))
		if !c.hasExtension(ext) {
			return nil
		}

		// Read file
		content, err := os.ReadFile(path)
		if err != nil {
			return nil // Skip unreadable files
		}

		relPath, _ := filepath.Rel(c.path, path)
		docs = append(docs, Document{
			ID:      path,
			Content: string(content),
			Source:  c.name,
			Title:   relPath,
			Metadata: map[string]string{
				"path": path,
				"ext":  ext,
			},
		})

		return nil
	})
	if err != nil {
		return err
	}

	c.mu.Lock()
	c.documents = docs
	c.mu.Unlock()

	return nil
}

func (c *FileChannel) Search(ctx context.Context, query string, limit int) ([]Document, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Simple keyword search - for production, use embeddings
	queryLower := strings.ToLower(query)
	queryWords := strings.Fields(queryLower)

	var results []Document
	for _, doc := range c.documents {
		contentLower := strings.ToLower(doc.Content)
		titleLower := strings.ToLower(doc.Title)

		// Score based on keyword matches
		score := 0.0
		for _, word := range queryWords {
			if strings.Contains(titleLower, word) {
				score += 2.0 // Title matches weighted higher
			}
			score += float64(strings.Count(contentLower, word)) * 0.1
		}

		if score > 0 {
			result := doc
			result.Score = score
			results = append(results, result)
		}
	}

	// Sort by score (simple bubble sort for small datasets)
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].Score > results[i].Score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	// Limit results
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

func (c *FileChannel) Close() error {
	return nil
}

func (c *FileChannel) hasExtension(ext string) bool {
	for _, e := range c.extensions {
		if strings.EqualFold(e, ext) {
			return true
		}
	}
	return false
}
