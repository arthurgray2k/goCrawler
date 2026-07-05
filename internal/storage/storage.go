package storage

import "sync"

// Result represents the data extracted from a crawled page.
type Result struct {
	URL         string
	Title       string
	StatusCode  int
	ContentType string
	Depth       int
	Error       string
}

// Storage manages visited URLs and crawl results.
// It is safe for concurrent use.
type Storage struct {
	mu      sync.RWMutex
	visited map[string]struct{}
	results []Result
}

// New creates a new Storage instance.
func New() *Storage {
	return &Storage{
		visited: make(map[string]struct{}),
		results: make([]Result, 0),
	}
}

// Visit checks if a URL has been visited. If not, it marks it as visited.
// It returns true if the URL was already visited, false otherwise.
func (s *Storage) Visit(url string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.visited[url]; ok {
		return true
	}

	s.visited[url] = struct{}{}
	return false
}

// SaveResult appends a new crawl result.
func (s *Storage) SaveResult(res Result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results = append(s.results, res)
}

// Results returns a copy of all saved results.
func (s *Storage) Results() []Result {
	s.mu.RLock()
	defer s.mu.RUnlock()

	resCopy := make([]Result, len(s.results))
	copy(resCopy, s.results)
	return resCopy
}

// VisitedCount returns the total number of unique visited URLs.
func (s *Storage) VisitedCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.visited)
}
