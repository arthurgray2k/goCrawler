package storage

import (
	"sync"
	"testing"
)

func TestStorage_Visit(t *testing.T) {
	s := New()

	url := "https://example.com"

	// First visit should return false (not visited before)
	if s.Visit(url) {
		t.Errorf("Expected first Visit to return false")
	}

	// Second visit should return true (already visited)
	if !s.Visit(url) {
		t.Errorf("Expected second Visit to return true")
	}

	if s.VisitedCount() != 1 {
		t.Errorf("Expected VisitedCount 1, got %d", s.VisitedCount())
	}
}

func TestStorage_SaveResult(t *testing.T) {
	s := New()
	res := Result{
		URL:         "https://example.com",
		Title:       "Example Domain",
		StatusCode:  200,
		ContentType: "text/html",
		Depth:       0,
	}

	s.SaveResult(res)

	results := s.Results()
	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}

	if results[0].URL != "https://example.com" {
		t.Errorf("Expected URL 'https://example.com', got '%s'", results[0].URL)
	}

	// Modifying the returned slice shouldn't modify the internal slice
	results[0].URL = "https://modified.com"
	if s.Results()[0].URL != "https://example.com" {
		t.Errorf("Internal slice was modified, copy not working correctly")
	}
}

func TestStorage_Concurrent(t *testing.T) {
	s := New()
	var wg sync.WaitGroup

	numWorkers := 10
	iterations := 100

	// Concurrent Visit
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				// All workers hitting the same URL
				s.Visit("https://example.com")
			}
		}(i)
	}

	// Concurrent SaveResult
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				s.SaveResult(Result{URL: "https://example.com"})
			}
		}(i)
	}

	wg.Wait()

	if s.VisitedCount() != 1 {
		t.Errorf("Expected 1 unique visited URL, got %d", s.VisitedCount())
	}

	if len(s.Results()) != numWorkers*iterations {
		t.Errorf("Expected %d results, got %d", numWorkers*iterations, len(s.Results()))
	}
}
