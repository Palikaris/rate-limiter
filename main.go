package main

import (
	"fmt"
	"log"

	"github.com/Palikaris/rate-limiter/limiter"
	"github.com/Palikaris/rate-limiter/server"
)

func main() {
	// Create rate limiter
	rateLimiter := limiter.NewTokenBucketLimiter(3, 1)

	// Create server
	srv := server.NewServer(rateLimiter)

	// Start server
	fmt.Println("Starting server on :8080")
	if err := srv.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}
