package saweraspay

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
	// DefaultBaseURL is Saweria's backend host. Override via WithBaseURL for testing.
	DefaultBaseURL = "https://backend.saweria.co"

	// DefaultUserAgent mimics a modern browser since Saweria's backend
	// is meant to be called from saweria.co's web frontend.
	DefaultUserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"

	// DefaultTimeout caps each round-trip. Saweria proxies external payment
	// gateways (Midtrans, Xendit, DANA) so allow generous time.
	DefaultTimeout = 30 * time.Second
)

// Client is a Saweria HTTP client. It is safe for concurrent use.
type Client struct {
	username   string
	userID     string
	baseURL    string
	userAgent  string
	httpClient *http.Client
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the Saweria backend host (useful for tests).
func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = url }
}

// WithHTTPClient replaces the underlying http.Client (e.g., to customise transport, retries).
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.httpClient = h }
}

// WithUserAgent overrides the User-Agent header sent to Saweria.
func WithUserAgent(ua string) Option {
	return func(c *Client) { c.userAgent = ua }
}

// NewClient builds a Saweria HTTP client.
//
// username is the donation page slug (e.g. "johndoe" from saweria.co/johndoe); it is
// used to build the calculate endpoint URL and the Referer header.
//
// userID is the account UUID owning the donations; it is used as the path
// parameter of the generate (snap) endpoint.
//
// Both can be changed per Client; create multiple clients to bill multiple
// Saweria accounts from the same process.
func NewClient(username, userID string, opts ...Option) *Client {
	c := &Client{
		username:   username,
		userID:     userID,
		baseURL:    DefaultBaseURL,
		userAgent:  DefaultUserAgent,
		httpClient: &http.Client{Timeout: DefaultTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Username returns the donation slug configured on the client.
func (c *Client) Username() string { return c.username }

// UserID returns the account UUID configured on the client.
func (c *Client) UserID() string { return c.userID }

func (c *Client) postJSON(ctx context.Context, path string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("saweraspay: marshal body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("saweraspay: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Origin", "https://saweria.co")
	req.Header.Set("Referer", "https://saweria.co/"+c.username)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("saweraspay: do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1 MiB cap
	if err != nil {
		return fmt.Errorf("saweraspay: read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("saweraspay: decode response: %w (body=%s)", err, string(respBody))
	}
	return nil
}

func (c *Client) checkConfigured() error {
	if c.username == "" {
		return ErrMissingUsername
	}
	if c.userID == "" {
		return ErrMissingUserID
	}
	return nil
}

func validateCustomer(ci CustomerInfo) error {
	if ci.FirstName == "" {
		return ErrEmptyFirstName
	}
	if ci.Email == "" {
		return ErrEmptyEmail
	}
	return nil
}
