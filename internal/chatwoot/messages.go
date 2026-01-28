package chatwoot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// GetMessages fetches messages from a conversation
func (c *Client) GetMessages(ctx context.Context, conversationID int) ([]Message, error) {
	url := fmt.Sprintf("%s/api/v1/accounts/%d/conversations/%d/messages",
		c.baseURL, c.accountID, conversationID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("api_access_token", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("chatwoot API error: %d", resp.StatusCode)
	}

	var result struct {
		Payload []Message `json:"payload"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return result.Payload, nil
}

// GetConversation fetches conversation details
func (c *Client) GetConversation(ctx context.Context, conversationID int) (*Conversation, error) {
	url := fmt.Sprintf("%s/api/v1/accounts/%d/conversations/%d",
		c.baseURL, c.accountID, conversationID)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("api_access_token", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("chatwoot API error: %d", resp.StatusCode)
	}

	var conv Conversation
	if err := json.NewDecoder(resp.Body).Decode(&conv); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &conv, nil
}
