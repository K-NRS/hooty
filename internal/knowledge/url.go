package knowledge

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// URLChannel fetches and indexes content from URLs
type URLChannel struct {
	name            string
	urls            []string
	refreshInterval time.Duration
	followLinks     bool
	maxDepth        int

	mu        sync.RWMutex
	documents []Document
	lastLoad  time.Time
}

func NewURLChannel(cfg URLChannelConfig) *URLChannel {
	interval := 24 * time.Hour
	if cfg.RefreshInterval != "" {
		if d, err := time.ParseDuration(cfg.RefreshInterval); err == nil {
			interval = d
		}
	}
	maxDepth := cfg.MaxDepth
	if maxDepth == 0 {
		maxDepth = 1
	}
	return &URLChannel{
		name:            cfg.Name,
		urls:            cfg.URLs,
		refreshInterval: interval,
		followLinks:     cfg.FollowLinks,
		maxDepth:        maxDepth,
	}
}

func (c *URLChannel) Name() string { return c.name }
func (c *URLChannel) Type() string { return "url" }

func (c *URLChannel) Load(ctx context.Context) error {
	var docs []Document

	for _, url := range c.urls {
		doc, err := c.fetchURL(ctx, url)
		if err != nil {
			continue // Skip failed URLs
		}
		docs = append(docs, doc)

		// Optionally follow links (simple implementation)
		if c.followLinks && c.maxDepth > 1 {
			links := c.extractLinks(doc.Content, url)
			for _, link := range links {
				if len(docs) > 100 { // Safety limit
					break
				}
				if linkDoc, err := c.fetchURL(ctx, link); err == nil {
					docs = append(docs, linkDoc)
				}
			}
		}
	}

	c.mu.Lock()
	c.documents = docs
	c.lastLoad = time.Now()
	c.mu.Unlock()

	return nil
}

func (c *URLChannel) fetchURL(ctx context.Context, url string) (Document, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return Document{}, err
	}
	req.Header.Set("User-Agent", "Hooty/1.0 (AI Knowledge Bot)")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return Document{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1MB limit
	if err != nil {
		return Document{}, err
	}

	content := string(body)

	// Basic HTML to text conversion
	if strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		content = c.htmlToText(content)
	}

	title := c.extractTitle(string(body))
	if title == "" {
		title = url
	}

	return Document{
		ID:      url,
		Content: content,
		Source:  c.name,
		Title:   title,
		URL:     url,
		Metadata: map[string]string{
			"content_type": resp.Header.Get("Content-Type"),
		},
	}, nil
}

func (c *URLChannel) htmlToText(html string) string {
	// Remove script and style tags
	html = regexp.MustCompile(`(?is)<script.*?</script>`).ReplaceAllString(html, "")
	html = regexp.MustCompile(`(?is)<style.*?</style>`).ReplaceAllString(html, "")

	// Remove HTML tags
	html = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(html, " ")

	// Decode common entities
	html = strings.ReplaceAll(html, "&nbsp;", " ")
	html = strings.ReplaceAll(html, "&amp;", "&")
	html = strings.ReplaceAll(html, "&lt;", "<")
	html = strings.ReplaceAll(html, "&gt;", ">")
	html = strings.ReplaceAll(html, "&quot;", "\"")

	// Normalize whitespace
	html = regexp.MustCompile(`\s+`).ReplaceAllString(html, " ")

	return strings.TrimSpace(html)
}

func (c *URLChannel) extractTitle(html string) string {
	re := regexp.MustCompile(`(?i)<title[^>]*>([^<]+)</title>`)
	match := re.FindStringSubmatch(html)
	if len(match) > 1 {
		return strings.TrimSpace(match[1])
	}
	return ""
}

func (c *URLChannel) extractLinks(content, baseURL string) []string {
	re := regexp.MustCompile(`href=["']([^"']+)["']`)
	matches := re.FindAllStringSubmatch(content, -1)

	var links []string
	seen := make(map[string]bool)

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		link := match[1]

		// Skip anchors, javascript, mailto
		if strings.HasPrefix(link, "#") ||
			strings.HasPrefix(link, "javascript:") ||
			strings.HasPrefix(link, "mailto:") {
			continue
		}

		// Convert relative URLs
		if strings.HasPrefix(link, "/") {
			// Extract base domain
			parts := strings.SplitN(baseURL, "/", 4)
			if len(parts) >= 3 {
				link = parts[0] + "//" + parts[2] + link
			}
		} else if !strings.HasPrefix(link, "http") {
			continue // Skip other relative URLs for simplicity
		}

		if !seen[link] {
			seen[link] = true
			links = append(links, link)
		}
	}

	return links
}

func (c *URLChannel) Search(ctx context.Context, query string, limit int) ([]Document, error) {
	// Check if refresh needed
	c.mu.RLock()
	needsRefresh := time.Since(c.lastLoad) > c.refreshInterval
	c.mu.RUnlock()

	if needsRefresh {
		go c.Load(context.Background()) // Async refresh
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	queryLower := strings.ToLower(query)
	queryWords := strings.Fields(queryLower)

	var results []Document
	for _, doc := range c.documents {
		contentLower := strings.ToLower(doc.Content)
		titleLower := strings.ToLower(doc.Title)

		score := 0.0
		for _, word := range queryWords {
			if strings.Contains(titleLower, word) {
				score += 2.0
			}
			score += float64(strings.Count(contentLower, word)) * 0.1
		}

		if score > 0 {
			result := doc
			result.Score = score
			results = append(results, result)
		}
	}

	// Sort by score
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].Score > results[i].Score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}

func (c *URLChannel) Close() error {
	return nil
}
