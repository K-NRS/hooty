package knowledge

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
)

// Manager coordinates multiple knowledge channels
type Manager struct {
	channels map[string]Channel
	mu       sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		channels: make(map[string]Channel),
	}
}

// AddChannel registers a knowledge channel
func (m *Manager) AddChannel(ch Channel) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.channels[ch.Name()] = ch
}

// GetChannel retrieves a channel by name
func (m *Manager) GetChannel(name string) (Channel, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ch, ok := m.channels[name]
	return ch, ok
}

// LoadAll initializes all channels
func (m *Manager) LoadAll(ctx context.Context) error {
	m.mu.RLock()
	channels := make([]Channel, 0, len(m.channels))
	for _, ch := range m.channels {
		channels = append(channels, ch)
	}
	m.mu.RUnlock()

	for _, ch := range channels {
		slog.Info("loading knowledge channel", "name", ch.Name(), "type", ch.Type())
		if err := ch.Load(ctx); err != nil {
			slog.Error("failed to load channel", "name", ch.Name(), "error", err)
			// Continue loading other channels
		}
	}
	return nil
}

// Search queries all channels and merges results
func (m *Manager) Search(ctx context.Context, query string, limit int) ([]Document, error) {
	m.mu.RLock()
	channels := make([]Channel, 0, len(m.channels))
	for _, ch := range m.channels {
		channels = append(channels, ch)
	}
	m.mu.RUnlock()

	if len(channels) == 0 {
		return nil, nil
	}

	// Query all channels concurrently
	type result struct {
		docs []Document
		err  error
	}
	results := make(chan result, len(channels))

	var wg sync.WaitGroup
	for _, ch := range channels {
		wg.Add(1)
		go func(ch Channel) {
			defer wg.Done()
			docs, err := ch.Search(ctx, query, limit)
			results <- result{docs: docs, err: err}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect and merge results
	var allDocs []Document
	for r := range results {
		if r.err != nil {
			slog.Warn("channel search failed", "error", r.err)
			continue
		}
		allDocs = append(allDocs, r.docs...)
	}

	// Sort by score
	for i := 0; i < len(allDocs)-1; i++ {
		for j := i + 1; j < len(allDocs); j++ {
			if allDocs[j].Score > allDocs[i].Score {
				allDocs[i], allDocs[j] = allDocs[j], allDocs[i]
			}
		}
	}

	// Apply global limit
	if limit > 0 && len(allDocs) > limit {
		allDocs = allDocs[:limit]
	}

	return allDocs, nil
}

// SearchChannel queries a specific channel
func (m *Manager) SearchChannel(ctx context.Context, channelName, query string, limit int) ([]Document, error) {
	ch, ok := m.GetChannel(channelName)
	if !ok {
		return nil, fmt.Errorf("channel not found: %s", channelName)
	}
	return ch.Search(ctx, query, limit)
}

// BuildContext creates a context string from relevant documents
func (m *Manager) BuildContext(ctx context.Context, query string, maxDocs int, maxChars int) string {
	docs, err := m.Search(ctx, query, maxDocs)
	if err != nil || len(docs) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("Relevant knowledge:\n\n")

	totalChars := 0
	for i, doc := range docs {
		// Format document
		entry := fmt.Sprintf("--- [%s] %s ---\n%s\n\n", doc.Source, doc.Title, doc.Content)

		// Check if we'd exceed max chars
		if maxChars > 0 && totalChars+len(entry) > maxChars {
			// Truncate this document
			remaining := maxChars - totalChars - 50 // Leave room for truncation notice
			if remaining > 100 {
				entry = fmt.Sprintf("--- [%s] %s ---\n%s...[truncated]\n\n",
					doc.Source, doc.Title, doc.Content[:remaining])
				sb.WriteString(entry)
			}
			break
		}

		sb.WriteString(entry)
		totalChars += len(entry)

		if i >= maxDocs-1 {
			break
		}
	}

	return sb.String()
}

// Close releases all channel resources
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, ch := range m.channels {
		if err := ch.Close(); err != nil {
			slog.Error("failed to close channel", "name", name, "error", err)
		}
	}
	return nil
}

// ChannelCount returns the number of registered channels
func (m *Manager) ChannelCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.channels)
}

// ListChannels returns all channel names
func (m *Manager) ListChannels() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	names := make([]string, 0, len(m.channels))
	for name := range m.channels {
		names = append(names, name)
	}
	return names
}
