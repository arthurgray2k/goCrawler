package worker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"crawler/internal/fetcher"
	"crawler/internal/queue"
	"crawler/internal/storage"
)

type mockFetcher struct {
	responses map[string]func() *fetcher.Response
	errs      map[string]error
}

func (m *mockFetcher) Fetch(ctx context.Context, url string) (*fetcher.Response, error) {
	if err, ok := m.errs[url]; ok {
		return nil, err
	}
	if resFn, ok := m.responses[url]; ok {
		return resFn(), nil
	}
	return &fetcher.Response{
		StatusCode:  404,
		ContentType: "text/plain",
		Body:        io.NopCloser(strings.NewReader("Not Found")),
	}, nil
}

func TestWorker_FullCoverage(t *testing.T) {
	q := queue.New[Task]()
	store := storage.New()

	f := &mockFetcher{
		responses: map[string]func() *fetcher.Response{
			"https://example.com/page1": func() *fetcher.Response {
				return &fetcher.Response{
					StatusCode:  200,
					ContentType: "text/html",
					Body:        io.NopCloser(strings.NewReader(`<html><body><a href="/page2">Page 2</a><a href="https://other.com">Other</a></body></html>`)),
				}
			},
			"https://example.com/not-html": func() *fetcher.Response {
				return &fetcher.Response{
					StatusCode:  200,
					ContentType: "application/json",
					Body:        io.NopCloser(strings.NewReader(`{}`)),
				}
			},
		},
		errs: map[string]error{
			"https://example.com/error": errors.New("network error"),
		},
	}

	cfg := Config{
		AllowedDomains: []string{"https://example.com"},
		SameDomain:     true,
		MaxDepth:       2,
		MaxPages:       5,
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	w := New(1, q, store, f, cfg, logger)
	var activeTasks sync.WaitGroup

	ctx := context.Background()

	// 1. Normal process
	activeTasks.Add(1)
	store.Visit("https://example.com/page1")
	w.process(ctx, Task{URL: "https://example.com/page1", Depth: 0}, &activeTasks)

	// Verify enqueued link (should only enqueue same domain)
	task, ok := q.Pop()
	if !ok || task.URL != "https://example.com/page2" {
		t.Errorf("Expected enqueue of page2, got %v", task)
	}

	// 2. Fetch error
	activeTasks.Add(1)
	store.Visit("https://example.com/error")
	w.process(ctx, Task{URL: "https://example.com/error", Depth: 1}, &activeTasks)
	
	// 3. Not HTML
	activeTasks.Add(1)
	store.Visit("https://example.com/not-html")
	w.process(ctx, Task{URL: "https://example.com/not-html", Depth: 1}, &activeTasks)

	// 4. MaxDepth hit
	activeTasks.Add(1)
	w.process(ctx, Task{URL: "https://example.com/page1", Depth: 2}, &activeTasks)
	
	// 5. MaxPages hit
	cfg.MaxPages = 2
	w2 := New(2, q, store, f, cfg, logger)
	activeTasks.Add(1)
	// Because VisitedCount is 3, this is > MaxPages (2), it should return immediately
	w2.process(ctx, Task{URL: "https://example.com/page1", Depth: 0}, &activeTasks)

	// 6. Test Worker Run loop and context cancellation
	q2 := queue.New[Task]()
	w3 := New(3, q2, store, f, cfg, logger)
	var wg sync.WaitGroup
	wg.Add(1)
	cancelCtx, cancel := context.WithCancel(ctx)
	
	go w3.Run(cancelCtx, &activeTasks, &wg)

	time.Sleep(50 * time.Millisecond) // Let it block on Pop
	cancel()                          // Cancel context
	q2.Close()                        // Wake up Pop
	wg.Wait()                         // Should exit cleanly
}
