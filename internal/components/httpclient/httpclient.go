// Package httpclient sends the API requests every provider makes, with retries and size limits.
package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	maxAttempts      = 3
	requestTimeout   = 45 * time.Second
	maxResponseBytes = 20 << 20
	maxErrorChars    = 300
)

// Client is an HTTP client that retries when a provider is briefly overloaded.
type Client struct {
	http       *http.Client
	retryDelay time.Duration
}

// New returns a Client that waits retryDelay before the first retry and twice that before the next.
func New(retryDelay time.Duration) *Client {
	return &Client{http: &http.Client{Timeout: requestTimeout}, retryDelay: retryDelay}
}

// StatusError is a response outside the 2xx range.
type StatusError struct {
	Code int
	Body string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.Code, e.Body)
}

// GetJSON fetches url and decodes the JSON response into out.
func (c *Client) GetJSON(ctx context.Context, url string, headers map[string]string, out any) error {
	body, err := c.send(ctx, http.MethodGet, url, headers, nil)
	if err != nil {
		return err
	}
	return decode(body, out)
}

// PostJSON sends payload as JSON and returns the raw response body.
func (c *Client) PostJSON(ctx context.Context, url string, headers map[string]string, payload any) ([]byte, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode request: %w", err)
	}
	return c.send(ctx, http.MethodPost, url, headers, encoded)
}

func decode(body []byte, out any) error {
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func (c *Client) send(ctx context.Context, method, url string, headers map[string]string, payload []byte) ([]byte, error) {
	delay := c.retryDelay
	for attempt := 1; ; attempt++ {
		status, body, err := c.sendOnce(ctx, method, url, headers, payload)
		if err != nil {
			return nil, err
		}
		if status >= 200 && status < 300 {
			return body, nil
		}
		if attempt == maxAttempts || !isTemporary(status) {
			return nil, &StatusError{Code: status, Body: truncate(string(body))}
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
			delay *= 2
		}
	}
}

func (c *Client) sendOnce(ctx context.Context, method, url string, headers map[string]string, payload []byte) (status int, body []byte, err error) {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(payload))
	if err != nil {
		return 0, nil, fmt.Errorf("build request: %w", err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err = io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return 0, nil, fmt.Errorf("read response: %w", err)
	}
	return resp.StatusCode, body, nil
}

func isTemporary(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

func truncate(text string) string {
	runes := []rune(text)
	if len(runes) <= maxErrorChars {
		return text
	}
	return string(runes[:maxErrorChars]) + "…"
}
