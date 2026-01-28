package chatwoot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/servel-dev/hooty/internal/config"
)

type Client struct {
	baseURL   string
	apiKey    string
	accountID int
	http      *http.Client
}

func NewClient(cfg config.ChatwootConfig) *Client {
	return &Client{
		baseURL:   cfg.URL,
		apiKey:    cfg.APIKey,
		accountID: cfg.AccountID,
		http:      &http.Client{},
	}
}

func (c *Client) SendMessage(ctx context.Context, conversationID int, content string) error {
	url := fmt.Sprintf("%s/api/v1/accounts/%d/conversations/%d/messages",
		c.baseURL, c.accountID, conversationID)

	payload := map[string]interface{}{
		"content":      content,
		"message_type": "outgoing",
		"private":      false,
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api_access_token", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("chatwoot API error: %d", resp.StatusCode)
	}

	return nil
}

func (c *Client) AssignToTeam(ctx context.Context, conversationID int, teamID int) error {
	url := fmt.Sprintf("%s/api/v1/accounts/%d/conversations/%d/assignments",
		c.baseURL, c.accountID, conversationID)

	payload := map[string]interface{}{
		"team_id": teamID,
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api_access_token", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("chatwoot API error: %d", resp.StatusCode)
	}

	return nil
}

func (c *Client) UpdateConversationStatus(ctx context.Context, conversationID int, status string) error {
	url := fmt.Sprintf("%s/api/v1/accounts/%d/conversations/%d/toggle_status",
		c.baseURL, c.accountID, conversationID)

	payload := map[string]string{
		"status": status,
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api_access_token", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("chatwoot API error: %d", resp.StatusCode)
	}

	return nil
}
