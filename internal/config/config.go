package config

import "time"

// Config holds the configuration options for the crawler.
type Config struct {
	SeedURLs   []string
	MaxDepth   int
	MaxPages   int
	Workers    int
	Timeout    time.Duration
	Delay      time.Duration
	UserAgent  string
	SameDomain bool
}
