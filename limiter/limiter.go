package limiter

import "time"

type RateLimiter interface {
	// Basic method to check if a request is allowed
	Allow(identifier string) (result *RateLimitResult, err error)
	// Method to check if a request is allowed for N requests
	AllowN(identifier string, n int) (result *RateLimitResult, remaining int, err error)
}

type RateLimitResult struct {
	Allowed   bool
	Limit     int64
	Remaining int64
	ResetAt   time.Time
}
