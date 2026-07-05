package crawler

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"crawler/internal/config"
	"crawler/internal/fetcher"
	"crawler/internal/queue"
	"crawler/internal/storage"
	"crawler/internal/worker"
	"crawler/pkg/urlutil"
)

// Crawler coordinates the crawling process using workers, a queue, and storage.
type Crawler struct {
	cfg    config.Config
	logger *slog.Logger
	store  *storage.Storage
}

// New creates a new Crawler.
func New(cfg config.Config, logger *slog.Logger) *Crawler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Crawler{
		cfg:    cfg,
		logger: logger,
		store:  storage.New(),
	}
}

// Run starts the crawling process and blocks until all tasks are completed
// or the context is canceled.
func (c *Crawler) Run(ctx context.Context) {
	start := time.Now()

	q := queue.New[worker.Task]()
	f := fetcher.New(c.cfg.UserAgent, c.cfg.Timeout, c.cfg.Delay)

	var activeTasks sync.WaitGroup
	var workersWg sync.WaitGroup

	workerCfg := worker.Config{
		AllowedDomains: c.cfg.SeedURLs,
		SameDomain:     c.cfg.SameDomain,
		MaxDepth:       c.cfg.MaxDepth,
		MaxPages:       c.cfg.MaxPages,
	}

	numWorkers := c.cfg.Workers
	if numWorkers <= 0 {
		numWorkers = 10
	}

	// Start workers
	for i := 0; i < numWorkers; i++ {
		w := worker.New(i, q, c.store, f, workerCfg, c.logger)
		workersWg.Add(1)
		go w.Run(ctx, &activeTasks, &workersWg)
	}

	// Enqueue initial seed URLs
	for _, seed := range c.cfg.SeedURLs {
		if !c.store.Visit(seed) {
			activeTasks.Add(1)
			q.Push(worker.Task{URL: seed, Depth: 0})
		}
	}

	// Wait for all active tasks to complete or context cancellation
	done := make(chan struct{})
	go func() {
		activeTasks.Wait()
		close(done)
	}()

	select {
	case <-done:
		c.logger.Info("All tasks completed")
	case <-ctx.Done():
		c.logger.Info("Crawler stopped by context")
	}

	// Close queue so workers can cleanly exit
	q.Close()

	// Wait for all workers to shut down
	workersWg.Wait()

	c.printSummary(time.Since(start))
}

func (c *Crawler) printSummary(elapsed time.Duration) {
	results := c.store.Results()

	uniqueURLs := c.store.VisitedCount()
	pagesCrawled := 0
	brokenLinks := 0
	externalURLs := 0

	for _, r := range results {
		if r.Error != "" || r.StatusCode >= 400 || r.StatusCode == 0 {
			brokenLinks++
		} else {
			pagesCrawled++
		}

		isInternal := false
		for _, seed := range c.cfg.SeedURLs {
			if urlutil.IsSameDomain(r.URL, seed) {
				isInternal = true
				break
			}
		}
		if !isInternal {
			externalURLs++
		}
	}

	fmt.Printf("\nPages crawled : %d\n", pagesCrawled)
	fmt.Printf("Unique URLs : %d\n", uniqueURLs)
	if externalURLs > 0 {
		fmt.Printf("External URLs : %d\n", externalURLs)
	}
	if brokenLinks > 0 {
		fmt.Printf("Broken links : %d\n", brokenLinks)
	}
	fmt.Printf("Elapsed time : %v\n", elapsed)
}

// Results returns all results gathered during the crawl.
func (c *Crawler) Results() []storage.Result {
	return c.store.Results()
}
