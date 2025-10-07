package limiter

import (
	"sync"
	"time"
)

// bucketState holds the state for each identifier's token bucket
type bucketState struct {
	tokens     int64
	lastRefill time.Time
	mu         sync.Mutex
}

// Simple token bucket implementation without external store
type SimpleTokenBucket struct {
	capacity   int64
	refillRate int64    // tokens per second
	buckets    sync.Map // map[string]*bucketState
}

// NewTokenBucketLimiter initializes a new SimpleTokenBucket limiter
func NewTokenBucketLimiter(capacity int64, refillRate int64) *SimpleTokenBucket {
	return &SimpleTokenBucket{
		capacity:   capacity,
		refillRate: refillRate,
		buckets:    sync.Map{},
	}
}

// Helper function that gets or creates a bucket for an identifier
func (l *SimpleTokenBucket) getOrCreateBucket(identifier string) *bucketState {
	// Try to load existing bucket
	if val, ok := l.buckets.Load(identifier); ok {
		return val.(*bucketState)
	}

	// Create new bucket
	newBucket := &bucketState{
		tokens:     l.capacity,
		lastRefill: time.Now(),
	}

	// Atomically store if not exists
	actual, _ := l.buckets.LoadOrStore(identifier, newBucket)
	return actual.(*bucketState)
}

// Refill tokens based on elapsed time
func (l *SimpleTokenBucket) refillTokensLocked(bucket *bucketState, now time.Time) {
	elapsed := now.Sub(bucket.lastRefill).Seconds()
	bucket.tokens += int64(elapsed * float64(l.refillRate))
	if bucket.tokens > l.capacity {
		bucket.tokens = l.capacity
	}
	bucket.lastRefill = now
}

// Allow checks if a request is allowed under the token bucket algorithm
func (l *SimpleTokenBucket) Allow(identifier string) (*RateLimitResult, error) {
	bucket := l.getOrCreateBucket(identifier)

	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	now := time.Now()
	l.refillTokensLocked(bucket, now)

	var result RateLimitResult
	result.Limit = l.capacity

	if bucket.tokens > 0 {
		bucket.tokens--
		result.Allowed = true
		result.Remaining = bucket.tokens // After consumption
	} else {
		result.Allowed = false
		result.Remaining = 0
	}

	// Calculate reset time
	if result.Allowed && bucket.tokens < l.capacity {
		tokensNeeded := float64(l.capacity - bucket.tokens)
		secondsToFull := tokensNeeded / float64(l.refillRate)
		result.ResetAt = bucket.lastRefill.Add(time.Duration(secondsToFull * float64(time.Second)))
	} else if !result.Allowed {
		secondsToNext := 1.0 / float64(l.refillRate)
		result.ResetAt = bucket.lastRefill.Add(time.Duration(secondsToNext * float64(time.Second)))
	} else {
		result.ResetAt = time.Now()
	}

	return &result, nil
}

func (l *SimpleTokenBucket) AllowN(identifier string, n int) (*RateLimitResult, int, error) {
	// placeholder for AllowN implementation
	return nil, 0, nil
}
