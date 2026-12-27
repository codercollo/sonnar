package payhero

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Config struct {
	BaseURL    string
	BasicToken string // Raw base64 token without "Basic " prefix.
	Timeout    time.Duration
}

type Client struct {
	baseURL    string
	basicToken string
	httpClient *http.Client
}

func NewClient(cfg Config) *Client {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &Client{
		baseURL:    strings.TrimRight(cfg.BaseURL, "/"),
		basicToken: strings.TrimSpace(strings.TrimPrefix(cfg.BasicToken, "Basic ")),
		httpClient: &http.Client{Timeout: timeout},
	}
}

type STKPushRequest struct {
	Amount            int64  `json:"amount"`
	PhoneNumber       string `json:"phone_number"`
	ChannelID         int64  `json:"channel_id"`
	Provider          string `json:"provider"`
	ExternalReference string `json:"external_reference"`
	CallbackURL       string `json:"callback_url"`
}

type STKPushResponse struct {
	Success           bool   `json:"success"`
	Status            string `json:"status,omitempty"`
	Reference         string `json:"reference,omitempty"`
	CheckoutRequestID string `json:"CheckoutRequestID,omitempty"`
	ExternalReference string `json:"external_reference,omitempty"`
}

func (c *Client) InitiateSTKPush(ctx context.Context, req STKPushRequest) (*STKPushResponse, error) {
	if req.Provider == "" {
		req.Provider = "m-pesa"
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal stk push: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v2/payments", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build stk push request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Basic "+c.basicToken)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("payhero stk push failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("payhero unexpected status %d", resp.StatusCode)
	}

	var out STKPushResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode stk push response: %w", err)
	}
	return &out, nil
}
