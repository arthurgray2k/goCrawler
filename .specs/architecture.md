# Crawler Architecture Specification

## Overview
A production-quality concurrent web crawler in Go, designed for extensibility, robustness, and clean architecture.

## Components
- **cmd/crawler**: CLI entry point. Parses arguments and initializes the crawler.
- **internal/config**: Holds configuration options (depth, workers, timeouts, etc.).
- **internal/crawler**: Orchestrates the crawling process. Manages workers, queue, and storage.
- **internal/fetcher**: Handles HTTP requests, timeouts, and rate limiting/delays.
- **internal/parser**: Parses HTML to extract links, titles, and metadata using a memory-efficient Tokenizer.
- **internal/queue**: Thread-safe, unbounded generic queue utilizing `sync.Cond` for managing tasks.
- **internal/worker**: Worker logic to fetch, parse, and enqueue new links. Validates constraints like `MaxPages`, `MaxDepth`, and `SameDomain` (matching against a list of allowed seed domains).
- **internal/storage**: Thread-safe storage storing visited URLs and crawl results (including titles, status codes, and network errors) for deduplication.
- **pkg/urlutil**: Utility for URL normalization, validation, and filtering.

## Concurrency Model
The crawler uses a worker pool pattern to achieve high concurrency without overwhelming system resources.
- A central thread-safe `queue` manages pending URLs.
- A fixed number of `workers` (goroutines) fetch URLs from the `queue`.
- Workers use `fetcher` to get page content and `parser` to extract links.
- Extracted links are normalized via `urlutil`.
- New links are checked against `storage` (visited). Unvisited links are pushed to the `queue`.
- A `sync.WaitGroup` tracks active processing tasks globally. When the active task count reaches zero, the orchestrator closes the queue, prompting all workers to exit safely.
- `context.Context` is used throughout for graceful cancellation (via `os.Interrupt`) and timeouts.
