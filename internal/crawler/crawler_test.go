package crawler

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"crawler/internal/config"
)

func TestCrawler_Run(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/page1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<html><body><a href="/page2">Page 2</a></body></html>`))
	})
	mux.HandleFunc("/page2", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<html><body><a href="/page3">Page 3</a></body></html>`))
	})
	mux.HandleFunc("/page3", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<html><body>End</body></html>`))
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	cfg := config.Config{
		SeedURLs:   []string{ts.URL + "/page1"},
		MaxDepth:   3,
		MaxPages:   10,
		Workers:    2,
		Timeout:    2 * time.Second,
		SameDomain: true,
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	c := New(cfg, logger)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	c.Run(ctx)

	results := c.Results()
	if len(results) != 3 {
		t.Fatalf("Expected 3 results, got %d", len(results))
	}

	urls := make(map[string]bool)
	for _, res := range results {
		urls[res.URL] = true
	}

	if !urls[ts.URL+"/page1"] || !urls[ts.URL+"/page2"] || !urls[ts.URL+"/page3"] {
		t.Errorf("Missing expected URLs in results")
	}
}

func TestCrawler_Cancellation(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1 * time.Second) // Slow response to force timeout
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	cfg := config.Config{
		SeedURLs: []string{ts.URL},
		Workers:  1,
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	c := New(cfg, logger)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	c.Run(ctx)
	elapsed := time.Since(start)

	if elapsed > 500*time.Millisecond {
		t.Errorf("Crawler did not stop promptly on cancellation, took %v", elapsed)
	}
}
