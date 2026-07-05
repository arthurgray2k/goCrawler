package fetcher

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPFetcher_Fetch(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "TestBot/1.0" {
			t.Errorf("Expected User-Agent 'TestBot/1.0', got '%s'", r.Header.Get("User-Agent"))
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<html><body>Hello</body></html>`))
	}))
	defer ts.Close()

	f := New("TestBot/1.0", 5*time.Second, 0)

	ctx := context.Background()
	res, err := f.Fetch(ctx, ts.URL)
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", res.StatusCode)
	}

	if !strings.Contains(res.ContentType, "text/html") {
		t.Errorf("Expected content type text/html, got %s", res.ContentType)
	}

	body, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(body), "Hello") {
		t.Errorf("Expected body to contain 'Hello', got %s", string(body))
	}
}

func TestHTTPFetcher_RateLimiter(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	delay := 100 * time.Millisecond
	f := New("TestBot", 5*time.Second, delay)

	start := time.Now()
	ctx := context.Background()

	// First request might not be delayed because time.Tick could fire immediately
	// depending on timing, but two subsequent requests must take at least 1 delay.
	// We'll do 3 requests to guarantee at least 2 delays.
	for i := 0; i < 3; i++ {
		res, err := f.Fetch(ctx, ts.URL)
		if err != nil {
			t.Fatalf("Fetch failed: %v", err)
		}
		res.Body.Close()
	}

	elapsed := time.Since(start)
	if elapsed < 2*delay {
		t.Errorf("Expected elapsed time >= %v, got %v", 2*delay, elapsed)
	}
}

func TestHTTPFetcher_ContextCancellation(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond) // Simulate slow response
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	f := New("TestBot", 5*time.Second, 0)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := f.Fetch(ctx, ts.URL)
	if err == nil {
		t.Fatalf("Expected error due to context timeout, got nil")
	}
}
