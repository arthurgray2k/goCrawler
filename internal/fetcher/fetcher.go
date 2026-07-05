package fetcher

import (
	"context"
	"io"
	"net/http"
	"time"
)

// Response contains the result of a fetch operation.
type Response struct {
	Body        io.ReadCloser
	StatusCode  int
	ContentType string
}

// Fetcher defines the interface for fetching URLs.
type Fetcher interface {
	Fetch(ctx context.Context, url string) (*Response, error)
}

// HTTPFetcher implements the Fetcher interface using a standard HTTP client.
type HTTPFetcher struct {
	client      *http.Client
	userAgent   string
	rateLimiter <-chan time.Time
}

// New creates a new HTTPFetcher.
// If delay is greater than 0, it ensures that requests are globally rate-limited to that delay.
func New(userAgent string, timeout time.Duration, delay time.Duration) *HTTPFetcher {
	client := &http.Client{
		Timeout: timeout,
	}

	var limiter <-chan time.Time
	if delay > 0 {
		limiter = time.Tick(delay)
	}

	return &HTTPFetcher{
		client:      client,
		userAgent:   userAgent,
		rateLimiter: limiter,
	}
}

// Fetch performs an HTTP GET request to the specified URL.
// It respects the context for cancellation and the configured rate limit.
func (f *HTTPFetcher) Fetch(ctx context.Context, url string) (*Response, error) {
	if f.rateLimiter != nil {
		select {
		case <-f.rateLimiter:
			// Proceed
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	if f.userAgent != "" {
		req.Header.Set("User-Agent", f.userAgent)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}

	return &Response{
		Body:        resp.Body,
		StatusCode:  resp.StatusCode,
		ContentType: resp.Header.Get("Content-Type"),
	}, nil
}
