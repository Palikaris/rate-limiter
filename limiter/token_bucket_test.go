package limiter

import (
	"testing"
	"time"
)

// TestTokenBucket_Allow_BurstCapacity tests the burst capacity of the token bucket limiter
func TestTokenBucket_Allow_BurstCapacity(t *testing.T) {
	limiter := NewTokenBucketLimiter(5, 1)

	// Should allow 5 requests immediately (burst)
	for i := 0; i < 5; i++ {
		result, err := limiter.Allow("user:123")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !result.Allowed {
			t.Errorf("request %d should be allowed", i+1)
		}
	}

	// 6th request should be denied
	result, err := limiter.Allow("user:123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Allowed {
		t.Error("request beyond burst should be denied")
	}
}

// TestTokenBucket_AllowN tests the AllowN method of the token bucket limiter
func TestTokenBucket_Allow_Refill(t *testing.T) {
	limiter := NewTokenBucketLimiter(5, 2) // 2 tokens per second

	// Exhaust bucket
	for i := 0; i < 5; i++ {
		limiter.Allow("user:456")
	}

	// Should be denied
	result, _ := limiter.Allow("user:456")
	if result.Allowed {
		t.Error("should be denied after exhausting bucket")
	}

	// Wait 1 second (should refill 2 tokens)
	time.Sleep(1 * time.Second)

	// Should allow 2 requests
	for i := 0; i < 2; i++ {
		result, err := limiter.Allow("user:456")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !result.Allowed {
			t.Errorf("request %d should be allowed after refill", i+1)
		}
	}

	// 3rd should be denied
	result, _ = limiter.Allow("user:456")
	if result.Allowed {
		t.Error("should be denied after refilled tokens exhausted")
	}
}

func TestTokenBucket_Allow_PerIdentifier(t *testing.T) {
	limiter := NewTokenBucketLimiter(5, 1)

	// Exhaust user1's bucket
	for i := 0; i < 5; i++ {
		limiter.Allow("user:1")
	}

	// user1 should be denied
	result, _ := limiter.Allow("user:1")
	if result.Allowed {
		t.Error("user:1 should be denied")
	}

	// user2 should still be allowed (separate bucket)
	result, _ = limiter.Allow("user:2")
	if !result.Allowed {
		t.Error("user:2 should be allowed (separate bucket)")
	}
}
