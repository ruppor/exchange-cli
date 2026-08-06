// Package api provides a client for the Frankfurter exchange rates API.
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultBaseURL is the public Frankfurter API v2 endpoint.
const DefaultBaseURL = "https://api.frankfurter.dev/v2"

// rateRow mirrors a single row returned by the /rates endpoint.
type rateRow struct {
	Date  string  `json:"date"`
	Base  string  `json:"base"`
	Quote string  `json:"quote"`
	Rate  float64 `json:"rate"`
}

// errorResponse mirrors the API's error body.
type errorResponse struct {
	Message string `json:"message"`
}

// Rates holds the latest exchange rates for a single base currency.
type Rates struct {
	Base      string             `json:"base"`
	Date      string             `json:"date"`
	Rates     map[string]float64 `json:"rates"`
	FetchedAt time.Time          `json:"fetched_at,omitempty"` // when the rates were downloaded
}

// Currency describes an available currency and its human-readable name.
type Currency struct {
	Code string `json:"iso_code"`
	Name string `json:"name"`
}

// Client talks to the Frankfurter API.
type Client struct {
	baseURL string
	http    *http.Client
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL (useful for self-hosting or testing).
func WithBaseURL(u string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(u, "/")
	}
}

// WithHTTPClient overrides the underlying HTTP client.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		c.http = h
	}
}

// NewClient creates a Client with sensible defaults.
func NewClient(opts ...Option) *Client {
	c := &Client{
		baseURL: DefaultBaseURL,
		http:    &http.Client{Timeout: 20 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// FetchRates retrieves the latest rates for the given base currency. When
// quotes is non-empty, the response is limited to those target currencies.
func (c *Client) FetchRates(ctx context.Context, base string, quotes []string) (*Rates, error) {
	base = strings.ToUpper(strings.TrimSpace(base))
	if base == "" {
		return nil, fmt.Errorf("base currency must not be empty")
	}

	q := url.Values{}
	q.Set("base", base)
	if len(quotes) > 0 {
		q.Set("quotes", strings.Join(normalize(quotes), ","))
	}

	endpoint := fmt.Sprintf("%s/rates?%s", c.baseURL, q.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch rates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, apiError(resp)
	}

	var rows []rateRow
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return nil, fmt.Errorf("decode rates: %w", err)
	}

	out := &Rates{Base: base, Rates: make(map[string]float64, len(rows)), FetchedAt: time.Now()}
	for _, row := range rows {
		out.Rates[row.Quote] = row.Rate
		if row.Date > out.Date {
			out.Date = row.Date
		}
	}
	if len(out.Rates) == 0 {
		return nil, fmt.Errorf("no rates returned for base %q", base)
	}
	return out, nil
}

// FetchCurrencies retrieves the list of available currencies.
func (c *Client) FetchCurrencies(ctx context.Context) ([]Currency, error) {
	endpoint := c.baseURL + "/currencies"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch currencies: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, apiError(resp)
	}

	var raw []Currency
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode currencies: %w", err)
	}

	out := make([]Currency, 0, len(raw))
	for _, c := range raw {
		if c.Code == "" {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

// apiError builds an error from a non-200 response.
func apiError(resp *http.Response) error {
	var e errorResponse
	if err := json.NewDecoder(resp.Body).Decode(&e); err == nil && e.Message != "" {
		return fmt.Errorf("api error (%d): %s", resp.StatusCode, e.Message)
	}
	return fmt.Errorf("api error: unexpected status %d", resp.StatusCode)
}

// normalize upper-cases and trims a slice of currency codes.
func normalize(codes []string) []string {
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		c = strings.ToUpper(strings.TrimSpace(c))
		if c != "" {
			out = append(out, c)
		}
	}
	return out
}
