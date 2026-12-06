package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultTimeout    = 30 * time.Second
	defaultMaxRetries = 3
	maxErrorBody      = 1 << 20
)

var (
	ErrUnauthorized = errors.New("backlog authentication failed")
	ErrForbidden    = errors.New("backlog operation forbidden")
	ErrNotFound     = errors.New("backlog resource not found")
	ErrRateLimited  = errors.New("backlog API rate limit exceeded")
	ErrServer       = errors.New("backlog API server error")
)

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient replaces the default HTTP client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) { c.httpClient = httpClient }
}

// WithMaxRetries sets the number of retries for safe (GET) requests.
func WithMaxRetries(maxRetries int) Option {
	return func(c *Client) { c.maxRetries = maxRetries }
}

// WithUserAgent sets the User-Agent header sent with every request.
func WithUserAgent(userAgent string) Option {
	return func(c *Client) { c.userAgent = userAgent }
}

// Client is a small Backlog API v2 client.
type Client struct {
	baseURL    *url.URL
	apiKey     string
	userAgent  string
	httpClient *http.Client
	maxRetries int
	requestMu  sync.Mutex
}

// New constructs a client. baseURL must be the Backlog space URL, without
// /api/v2. API keys are sent only through the Backlog-API-Key header.
func New(baseURL, apiKey string, opts ...Option) (*Client, error) {
	parsed, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("parse Backlog base URL: %w", err)
	}
	if parsed.Scheme != "https" {
		return nil, fmt.Errorf("Backlog base URL must use HTTPS")
	}
	if parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || (parsed.Path != "" && parsed.Path != "/") {
		return nil, fmt.Errorf("Backlog base URL must contain only a scheme and host")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("Backlog API key must not be empty")
	}

	c := &Client{
		baseURL:    parsed,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: defaultTimeout},
		maxRetries: defaultMaxRetries,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.httpClient == nil {
		return nil, errors.New("HTTP client must not be nil")
	}
	// Clone the supplied client so the redirect policy also applies to custom
	// transports without modifying the caller's client.
	secured := *c.httpClient
	secured.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	c.httpClient = &secured
	if c.maxRetries < 0 {
		return nil, errors.New("maximum retries must not be negative")
	}
	return c, nil
}

// APIError describes an error returned by Backlog without exposing request
// headers or credentials.
type APIError struct {
	StatusCode int
	Errors     []ErrorDetail
}

type ErrorDetail struct {
	Message  string `json:"message"`
	Code     int    `json:"code"`
	MoreInfo string `json:"moreInfo"`
}

func (e *APIError) Error() string {
	if len(e.Errors) == 0 {
		return fmt.Sprintf("Backlog API returned HTTP %d", e.StatusCode)
	}
	parts := make([]string, 0, len(e.Errors))
	for _, detail := range e.Errors {
		message := detail.Message
		if message == "" {
			message = "unspecified error"
		}
		parts = append(parts, fmt.Sprintf("%s (code %d)", message, detail.Code))
	}
	return fmt.Sprintf("Backlog API returned HTTP %d: %s", e.StatusCode, strings.Join(parts, "; "))
}

func (e *APIError) Unwrap() error {
	switch e.StatusCode {
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusForbidden:
		return ErrForbidden
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusTooManyRequests:
		return ErrRateLimited
	default:
		if e.StatusCode >= 500 {
			return ErrServer
		}
		return nil
	}
}

func (c *Client) do(ctx context.Context, method, apiPath string, form url.Values, result any) error {
	return c.doQuery(ctx, method, apiPath, nil, form, result)
}

func (c *Client) doQuery(ctx context.Context, method, apiPath string, query, form url.Values, result any) error {
	endpoint := *c.baseURL
	endpoint.RawQuery = query.Encode()
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/api/v2/" + strings.TrimLeft(apiPath, "/")

	// Backlog recommends serial requests per authenticated user. This client is
	// scoped to one credential, so serialize calls here.
	c.requestMu.Lock()
	defer c.requestMu.Unlock()

	for attempt := 0; ; attempt++ {
		var requestBody io.Reader
		if form != nil {
			requestBody = strings.NewReader(form.Encode())
		}
		req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), requestBody)
		if err != nil {
			return fmt.Errorf("create Backlog request: %w", err)
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Backlog-API-Key", c.apiKey)
		if c.userAgent != "" {
			req.Header.Set("User-Agent", c.userAgent)
		}
		if form != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("send Backlog request: %w", err)
		}

		if isSuccess(resp.StatusCode) {
			if result == nil {
				_, copyErr := io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorBody))
				closeErr := resp.Body.Close()
				return errors.Join(copyErr, closeErr)
			}
			// Project member and custom field lists can exceed the error-body cap.
			decodeErr := json.NewDecoder(resp.Body).Decode(result)
			closeErr := resp.Body.Close()
			if decodeErr != nil {
				return fmt.Errorf("decode Backlog response: %w", decodeErr)
			}
			return closeErr
		}

		apiErr := decodeAPIError(resp)
		shouldRetry := method == http.MethodGet && attempt < c.maxRetries &&
			(resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500)
		if !shouldRetry {
			return apiErr
		}
		if err := waitForRetry(ctx, resp.Header.Get("X-RateLimit-Reset"), attempt); err != nil {
			return err
		}
	}
}

func isSuccess(status int) bool { return status >= 200 && status < 300 }

func decodeAPIError(resp *http.Response) error {
	defer resp.Body.Close()
	var payload struct {
		Errors []ErrorDetail `json:"errors"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, maxErrorBody)).Decode(&payload)
	return &APIError{StatusCode: resp.StatusCode, Errors: payload.Errors}
}

func waitForRetry(ctx context.Context, reset string, attempt int) error {
	delay := time.Second << min(attempt, 5)
	if unix, err := strconv.ParseInt(reset, 10, 64); err == nil {
		if until := time.Until(time.Unix(unix, 0)); until > 0 {
			delay = until
		}
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
