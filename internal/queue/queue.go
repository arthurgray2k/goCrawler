package queue

import "sync"

// Queue is a thread-safe, unbounded queue for managing tasks.
type Queue[T any] struct {
	items []T
	mu    sync.Mutex
	cond  *sync.Cond
	done  bool
}

// New creates a new instance of Queue.
func New[T any]() *Queue[T] {
	q := &Queue[T]{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

// Push adds an item to the end of the queue and signals waiting workers.
func (q *Queue[T]) Push(item T) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.done {
		return
	}

	q.items = append(q.items, item)
	q.cond.Signal()
}

// Pop blocks until an item is available or the queue is closed.
// It returns the item and a boolean indicating success. If the queue is closed
// and empty, it returns the zero value and false.
func (q *Queue[T]) Pop() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	for len(q.items) == 0 && !q.done {
		q.cond.Wait()
	}

	if len(q.items) == 0 && q.done {
		var zero T
		return zero, false
	}

	item := q.items[0]
	// Prevent memory leaks by resetting the underlying array reference if necessary,
	// though standard slicing is generally fine. Here we just slice.
	q.items = q.items[1:]
	return item, true
}

// Close marks the queue as done and wakes up all waiting workers.
func (q *Queue[T]) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.done = true
	q.cond.Broadcast()
}
