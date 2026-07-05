# Crawler Usage Guide

This document provides examples and common workflows for using the concurrent web crawler.

## Basic Usage

To crawl a single website using the default options (10 workers, 10s timeout, infinite depth/pages):
```bash
./crawler.exe https://example.com
```

To crawl multiple websites concurrently (the crawler will only follow links matching the domains of the provided seeds if `-same-domain` is true):
```bash
./crawler.exe https://example.com https://golang.org
```

## Configuration Options

| Flag | Type | Default | Description |
|---|---|---|---|
| `-depth` | int | 0 | Maximum crawl depth (0 means unlimited). |
| `-pages` | int | 0 | Maximum number of unique pages to crawl across all workers (0 means unlimited). |
| `-workers` | int | 10 | Number of concurrent worker goroutines. |
| `-timeout` | string | 10s | Timeout for individual HTTP requests (e.g., 10s, 1m). |
| `-delay` | string | 0s | Global delay between requests (e.g., 500ms). Used for rate limiting. |
| `-user-agent` | string | GoCrawler/1.0 | Custom User-Agent header sent with every HTTP request. |
| `-same-domain` | bool | true | If true, restricts the crawler to only follow links on the same domains as the initial seed URLs. |

## Common Workflows

### 1. Shallow Smoke Test
Quickly test a site to ensure there are no obvious broken links on the landing page and one level deep.
```bash
./crawler.exe -depth 1 -workers 5 https://mysite.com
```

### 2. Deep Crawl with Rate Limiting
Crawl an entire domain thoroughly but add a delay between requests to avoid overwhelming the server or getting IP banned.
```bash
./crawler.exe -delay 250ms -workers 1 https://mysite.com
```
*(Note: A global delay of 250ms implies a maximum throughput of 4 requests per second across all workers. If you only want 4 requests per second, setting `-workers 1` is usually sufficient and safest).*

### 3. Broad External Discovery
Find all external links referenced on a target site. Set `-same-domain=false` to allow the crawler to discover URLs pointing anywhere on the internet. Limiting depth is highly recommended to avoid crawling the entire web.
```bash
./crawler.exe -same-domain=false -depth 2 -pages 1000 https://news.example.com
```

### 4. Custom User Agent Identification
Identify yourself appropriately to webmasters.
```bash
./crawler.exe -user-agent "MyCompanyBot/1.0 (+http://mycompany.com/bot)" https://example.com
```

## Example Output

When the crawler completes (or is gracefully stopped via `Ctrl+C`), it prints a summary:
```text
Pages crawled : 145
Unique URLs : 145
External URLs : 63
Broken links : 4
Elapsed time : 2.1s
```
