package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	maxResponseSize = 10 * 1024 * 1024 // 10MB
	maxBodyTruncate = 500
)

// Client wraps net/http.Client with Confluence-specific defaults.
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
	retries    int
	version    string
	logger     *slog.Logger
}

// New creates a Client for the given base URL and bearer token.
func New(baseURL, token string, timeout time.Duration, retries int, version string, logger *slog.Logger) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		retries: retries,
		version: version,
		logger:  logger,
	}
}

// Get performs an authenticated GET request and decodes JSON into dest.
func (c *Client) Get(ctx context.Context, path string, query url.Values, dest any) error {
	return c.do(ctx, http.MethodGet, path, query, nil, dest, "GET "+path)
}

// Post performs an authenticated POST request with a JSON body and decodes the response into dest.
func (c *Client) Post(ctx context.Context, path string, body any, dest any) error {
	return c.do(ctx, http.MethodPost, path, nil, body, dest, "POST "+path)
}

// Put performs an authenticated PUT request with a JSON body and decodes the response into dest.
func (c *Client) Put(ctx context.Context, path string, body any, dest any) error {
	return c.do(ctx, http.MethodPut, path, nil, body, dest, "PUT "+path)
}

// Delete performs an authenticated DELETE request.
func (c *Client) Delete(ctx context.Context, path string) error {
	return c.do(ctx, http.MethodDelete, path, nil, nil, nil, "DELETE "+path)
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, reqBody any, dest any, operation string) error {
	fullURL := c.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var bodyData []byte
	if reqBody != nil {
		var err error
		bodyData, err = json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("marshaling request body: %w", err)
		}
	}

	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<(attempt-1)) * time.Second //nolint:gosec // attempt is bounded by c.retries (max 3)
			if backoff > 10*time.Second {
				backoff = 10 * time.Second
			}
			c.logger.Warn("retrying Confluence API request",
				"attempt", attempt,
				"max", c.retries,
				"backoff", backoff,
				"operation", operation,
			)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		var bodyReader io.Reader
		if bodyData != nil {
			bodyReader = bytes.NewReader(bodyData)
		}

		req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
		if err != nil {
			return fmt.Errorf("creating request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "ccli/"+c.version)

		c.logger.Debug("sending request", "method", method, "url", fullURL)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed: %w", err)
			continue
		}

		if resp.StatusCode == 429 || resp.StatusCode >= 500 {
			body := readTruncatedBody(resp.Body)
			_ = resp.Body.Close()
			lastErr = &APIError{StatusCode: resp.StatusCode, Operation: operation, Body: body}
			continue
		}

		defer resp.Body.Close()

		if resp.StatusCode >= 400 {
			body := readTruncatedBody(resp.Body)
			return &APIError{StatusCode: resp.StatusCode, Operation: operation, Body: body}
		}

		if dest == nil {
			return nil
		}

		limited := io.LimitReader(resp.Body, maxResponseSize)
		if err := json.NewDecoder(limited).Decode(dest); err != nil {
			return fmt.Errorf("decoding response: %w", err)
		}
		return nil
	}

	return lastErr
}

func readTruncatedBody(r io.ReadCloser) string {
	data, err := io.ReadAll(io.LimitReader(r, maxBodyTruncate+1))
	if err != nil {
		return ""
	}
	s := string(data)
	if len(s) > maxBodyTruncate {
		return s[:maxBodyTruncate] + "..."
	}
	return s
}
