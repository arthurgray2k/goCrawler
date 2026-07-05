# Concurrent Web Crawler (Go)

A high-performance, production-quality concurrent web crawler written in Go.

## Features
- **Concurrent Processing**: Configurable worker pools with a thread-safe queue.
- **Robust Parsing**: Memory-efficient streaming HTML tokenizer.
- **Rate Limiting**: Configurable global delays to respect server limits.
- **Graceful Shutdown**: Fully supports context cancellation via `Ctrl+C`.
- **Duplicate Prevention**: Centralized thread-safe storage for unique URL discovery.

## Installation

```bash
go build -o crawler.exe ./cmd/crawler
```

## Usage

For comprehensive configuration options, CLI flags, and practical workflow examples (like smoke testing, deep crawling, and external discovery), please refer to the [USAGE.md](USAGE.md) guide.

## Architecture
- **cmd/crawler**: CLI entrypoint handling arguments and signals.
- **internal/config**: Typed configuration passed across packages.
- **internal/crawler**: Orchestrator that wires up workers, queues, and storage.
- **internal/worker**: Worker unit taking tasks, fetching, parsing, and enqueuing links.
- **internal/fetcher**: HTTP client handling rate limits and context timeouts.
- **internal/parser**: Low-allocation HTML parser extracting metadata and links.
- **internal/queue**: Generics-based unbounded thread-safe queue utilizing `sync.Cond`.
- **internal/storage**: Thread-safe store handling URL deduplication and results.
- **pkg/urlutil**: Pure functions for URL validation, resolution, and normalization.

## Testing
The project features > 80% code coverage. 
```bash
go test -cover ./...
```