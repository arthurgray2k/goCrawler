package worker

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"crawler/internal/fetcher"
	"crawler/internal/parser"
	"crawler/internal/queue"
	"crawler/internal/storage"
	"crawler/pkg/urlutil"
)

// Task represents a URL to be crawled and its depth in the crawl tree.
type Task struct {
	URL   string
	Depth int
}

// Config holds settings for a worker.
type Config struct {
	AllowedDomains []string
	SameDomain     bool
	MaxDepth       int
	MaxPages       int
}

// Worker processes tasks from the queue, fetches pages, and enqueues discovered links.
type Worker struct {
	id      int
	q       *queue.Queue[Task]
	store   *storage.Storage
	fetcher fetcher.Fetcher
	cfg     Config
	logger  *slog.Logger
}

// New creates a new Worker instance.
func New(id int, q *queue.Queue[Task], store *storage.Storage, fetcher fetcher.Fetcher, cfg Config, logger *slog.Logger) *Worker {
	if logger == nil {
		logger = slog.Default()
	}
	return &Worker{
		id:      id,
		q:       q,
		store:   store,
		fetcher: fetcher,
		cfg:     cfg,
		logger:  logger,
	}
}

// Run starts the worker loop. It reads from the queue until it is closed or context is canceled.
func (w *Worker) Run(ctx context.Context, activeTasks *sync.WaitGroup, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return
		default:
		}

		task, ok := w.q.Pop()
		if !ok {
			return // Queue closed and empty
		}

		w.process(ctx, task, activeTasks)
		activeTasks.Done()
	}
}

func (w *Worker) process(ctx context.Context, task Task, activeTasks *sync.WaitGroup) {
	// Stop processing if we've hit the max pages limit.
	if w.cfg.MaxPages > 0 && w.store.VisitedCount() > w.cfg.MaxPages {
		return
	}

	w.logger.Debug("Fetching", "worker", w.id, "url", task.URL, "depth", task.Depth)

	res, err := w.fetcher.Fetch(ctx, task.URL)
	if err != nil {
		w.logger.Error("Fetch failed", "url", task.URL, "error", err)
		w.store.SaveResult(storage.Result{
			URL:   task.URL,
			Depth: task.Depth,
			Error: err.Error(),
		})
		return
	}
	defer res.Body.Close()

	var pageData parser.PageData
	if strings.Contains(res.ContentType, "text/html") {
		pageData, err = parser.Parse(res.Body)
		if err != nil {
			w.logger.Error("Parse failed", "url", task.URL, "error", err)
		}
	}

	w.store.SaveResult(storage.Result{
		URL:         task.URL,
		Title:       pageData.Title,
		StatusCode:  res.StatusCode,
		ContentType: res.ContentType,
		Depth:       task.Depth,
	})

	// Do not enqueue children if we reached the maximum depth
	if w.cfg.MaxDepth > 0 && task.Depth >= w.cfg.MaxDepth {
		return
	}

	for _, link := range pageData.Links {
		normalized, err := urlutil.Normalize(link, task.URL)
		if err != nil || normalized == "" {
			continue
		}

		if w.cfg.SameDomain {
			allowed := false
			for _, domain := range w.cfg.AllowedDomains {
				if urlutil.IsSameDomain(normalized, domain) {
					allowed = true
					break
				}
			}
			if !allowed {
				continue
			}
		}

		// Pre-check max pages to avoid flooding the queue when near the limit
		if w.cfg.MaxPages > 0 && w.store.VisitedCount() >= w.cfg.MaxPages {
			break
		}

		if !w.store.Visit(normalized) {
			activeTasks.Add(1)
			w.q.Push(Task{
				URL:   normalized,
				Depth: task.Depth + 1,
			})
		}
	}
}
