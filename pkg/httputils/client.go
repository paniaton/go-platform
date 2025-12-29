package httputils

import (
	"bytes"
	"io"
	"net/http"
	"time"
)

// ClientConfig holds HTTP client configuration
type ClientConfig struct {
	Timeout    time.Duration
	MaxRetries int
	RetryDelay time.Duration
}

// Client wraps http.Client with retry logic
type Client struct {
	client *http.Client
	config ClientConfig
}

// NewClient creates a new HTTP client with retry support
func NewClient(config ClientConfig) *Client {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	return &Client{
		client: &http.Client{
			Timeout: config.Timeout,
		},
		config: config,
	}
}

// Do executes an HTTP request with retry logic
// Retries on 5xx errors and network failures
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	var resp *http.Response
	var err error

	// Save body for retries
	var bodyBytes []byte
	if req.Body != nil {
		bodyBytes, err = io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		req.Body.Close()
	}

	maxAttempts := c.config.MaxRetries + 1
	for attempt := 0; attempt < maxAttempts; attempt++ {
		// Restore body for retry
		if bodyBytes != nil {
			req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		resp, err = c.client.Do(req)

		// Success or non-retryable error
		if err == nil && resp.StatusCode < 500 {
			return resp, nil
		}

		// Last attempt, return as is
		if attempt == maxAttempts-1 {
			return resp, err
		}

		// Wait before retry
		if c.config.RetryDelay > 0 {
			time.Sleep(c.config.RetryDelay)
		}

		// Close response body before retry
		if resp != nil {
			resp.Body.Close()
		}
	}

	return resp, err
}
