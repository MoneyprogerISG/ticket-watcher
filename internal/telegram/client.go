package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	token      string
	chatID     int64
}

type sendMessageRequest struct {
	ChatID int64  `json:"chat_id"`
	Text   string `json:"text"`
}

func NewClient(token string, chatID int64) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: "https://api.telegram.org",
		token:   token,
		chatID:  chatID,
	}
}

func (c *Client) SendMessage(
	ctx context.Context,
	text string,
) error {
	url := fmt.Sprintf(
		"%s/bot%s/sendMessage",
		c.baseURL,
		c.token,
	)

	payload := sendMessageRequest{
		ChatID: c.chatID,
		Text:   text,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}

	body := bytes.NewReader(data)

	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost, url, body,
	)
	if err != nil {
		return fmt.Errorf("create telegram request failed")
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("telegram request failed")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d",
			resp.StatusCode)
	}

	return nil
}
