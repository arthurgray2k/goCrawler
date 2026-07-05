package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"time"

	"crawler/internal/config"
	"crawler/internal/crawler"
)

func main() {
	var (
		depth      = flag.Int("depth", 0, "Maximum crawl depth (0 for unlimited)")
		maxPages   = flag.Int("pages", 0, "Maximum number of pages to crawl (0 for unlimited)")
		workers    = flag.Int("workers", 10, "Number of concurrent workers")
		timeoutStr = flag.String("timeout", "10s", "Request timeout (e.g., 10s, 1m)")
		delayStr   = flag.String("delay", "0s", "Delay between requests globally (e.g., 500ms)")
		userAgent  = flag.String("user-agent", "GoCrawler/1.0", "User-Agent string")
		sameDomain = flag.Bool("same-domain", true, "Restrict crawling to the seed domains")
	)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: crawler [options] <url1> [<url2>...]\nOptions:\n")
		flag.PrintDefaults()
	}

	flag.Parse()
	seedURLs := flag.Args()

	if len(seedURLs) == 0 {
		flag.Usage()
		os.Exit(1)
	}

	timeout, err := time.ParseDuration(*timeoutStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid timeout format: %v\n", err)
		os.Exit(1)
	}

	delay, err := time.ParseDuration(*delayStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid delay format: %v\n", err)
		os.Exit(1)
	}

	// Ensure URLs have schemes
	for i, u := range seedURLs {
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			seedURLs[i] = "https://" + u
		}
	}

	cfg := config.Config{
		SeedURLs:   seedURLs,
		MaxDepth:   *depth,
		MaxPages:   *maxPages,
		Workers:    *workers,
		Timeout:    timeout,
		Delay:      delay,
		UserAgent:  *userAgent,
		SameDomain: *sameDomain,
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	c := crawler.New(cfg, logger)

	// Setup context with interrupt cancellation
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	logger.Info("Starting crawler...", "seeds", seedURLs, "workers", *workers)
	c.Run(ctx)
}
