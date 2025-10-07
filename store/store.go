package store

// RateLimitStore defines the interface for a rate limit storage backend.
type RateLimitStore interface {
	Increment(key string) (int64, error)
	Get(key string) (int64, error)
	Reset(key string) error
}
