package queue

import (
	"sync"
	"testing"
	"time"
)

func TestQueue_PushPop(t *testing.T) {
	q := New[int]()
	q.Push(1)
	q.Push(2)

	val, ok := q.Pop()
	if !ok || val != 1 {
		t.Errorf("Pop() = %v, %v; want 1, true", val, ok)
	}

	val, ok = q.Pop()
	if !ok || val != 2 {
		t.Errorf("Pop() = %v, %v; want 2, true", val, ok)
	}
}

func TestQueue_PopBlocking(t *testing.T) {
	q := New[string]()
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		val, ok := q.Pop()
		if !ok || val != "hello" {
			t.Errorf("Pop() = %v, %v; want 'hello', true", val, ok)
		}
	}()

	// Ensure the goroutine is blocked
	time.Sleep(50 * time.Millisecond)
	q.Push("hello")

	wg.Wait()
}

func TestQueue_Close(t *testing.T) {
	q := New[int]()
	var wg sync.WaitGroup

	// Start a worker that will be blocked
	wg.Add(1)
	go func() {
		defer wg.Done()
		val, ok := q.Pop()
		if ok || val != 0 {
			t.Errorf("Pop() after close = %v, %v; want 0, false", val, ok)
		}
	}()

	time.Sleep(50 * time.Millisecond)
	q.Close()
	wg.Wait()
}

func TestQueue_Concurrent(t *testing.T) {
	q := New[int]()
	var wg sync.WaitGroup

	numProducers := 10
	numConsumers := 10
	itemsPerProducer := 100

	// Start consumers
	var consumed int
	var mu sync.Mutex
	for i := 0; i < numConsumers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				_, ok := q.Pop()
				if !ok {
					return
				}
				mu.Lock()
				consumed++
				mu.Unlock()
			}
		}()
	}

	// Start producers
	var prodWg sync.WaitGroup
	for i := 0; i < numProducers; i++ {
		prodWg.Add(1)
		go func() {
			defer prodWg.Done()
			for j := 0; j < itemsPerProducer; j++ {
				q.Push(j)
			}
		}()
	}

	prodWg.Wait()
	// Allow consumers to process
	for {
		mu.Lock()
		c := consumed
		mu.Unlock()
		if c == numProducers*itemsPerProducer {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	q.Close()
	wg.Wait()

	if consumed != numProducers*itemsPerProducer {
		t.Errorf("Consumed %d items, want %d", consumed, numProducers*itemsPerProducer)
	}
}
