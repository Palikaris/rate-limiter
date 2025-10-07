package store

import "sync"

// InMemoryStore is a simple in-memory implementation of RateLimitStore.
type InMemoryStore struct {
	data map[string]int64
	mu   sync.RWMutex
}

// NewInMemoryStore initializes a new InMemoryStore.
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		data: make(map[string]int64),
	}
}

// Increment increases the count for the given key and returns the new count.
func (s *InMemoryStore) Increment(key string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key]++
	return s.data[key], nil
}

// Get retrieves the current count for the given key.
func (s *InMemoryStore) Get(key string) (int64, error) {
	s.mu.RLock()
	defer s.mu.Unlock()
	return s.data[key], nil
}

// Reset resets the count for the given key.
func (s *InMemoryStore) Reset(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
	return nil
}
