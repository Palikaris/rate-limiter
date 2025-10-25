package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Palikaris/rate-limiter/limiter"
)

// Server represents the rate limiting server
type Server struct {
	limiter   limiter.RateLimiter
	startTime time.Time
}

// NewServer creates a new Server instance
func NewServer(limiter limiter.RateLimiter) *Server {
	return &Server{
		limiter:   limiter,
		startTime: time.Now(),
	}
}

// Start the HTTP server
func (s *Server) Start(addr string) error {
	// Register routes
	http.HandleFunc("/check", s.handleCheck)
	http.HandleFunc("/health", s.handleHealth)

	// Start server
	return http.ListenAndServe(addr, nil)
}

// Request and Response structs
type CheckRequest struct {
	Identifier string `json:"identifier"`
	Resource   string `json:"resource,omitempty"`
}

// Response struct for /check endpoint
type CheckResponse struct {
	Allowed    bool    `json:"allowed"`
	Limit      int64   `json:"limit"`
	Remaining  int64   `json:"remaining"`
	ResetAt    string  `json:"reset_at"`
	RetryAfter float64 `json:"retry_after,omitempty"`
}

// Response struct for /health endpoint
type HealthResponse struct {
	Status        string `json:"status"`
	UptimeSeconds int64  `json:"uptime_seconds"`
}

// Helper functions
// Parse JSON from request body
func parseCheckRequest(r *http.Request) (*CheckRequest, error) {
	defer r.Body.Close()
	var req CheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	return &req, nil
}

// Write JSON response
func writeJSON(w http.ResponseWriter, status int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}

// Extract identifier from request (fallback to IP if not provided)
func getIdentifier(r *http.Request, req *CheckRequest) string {
	if req.Identifier != "" {
		return req.Identifier
	}

	// Check X-Forwarded-For header (if behind proxy/load balancer)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}

	return r.RemoteAddr
}

// Handlers
func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	// Verify HTTP method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request
	req, err := parseCheckRequest(r)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Get identifier
	identifier := getIdentifier(r, req)

	// Check rate limit
	result, err := s.limiter.Allow(identifier)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Calculate retry after (clamped to 0)
	retryAfter := time.Until(result.ResetAt).Seconds()
	if retryAfter < 0 {
		retryAfter = 0
	}

	resp := CheckResponse{
		Allowed:    result.Allowed,
		Limit:      result.Limit,
		Remaining:  result.Remaining,
		ResetAt:    result.ResetAt.Format(time.RFC3339),
		RetryAfter: retryAfter,
	}

	// set headers
	w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", result.Limit))
	w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining))
	w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", result.ResetAt.Unix()))

	// Set status code
	status := http.StatusOK
	if !result.Allowed {
		status = http.StatusTooManyRequests
		w.Header().Set("Retry-After", fmt.Sprintf("%.0f", retryAfter))
	}

	if err := writeJSON(w, status, resp); err != nil {
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
	}
}

// Simple health check endpoint
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	resp := HealthResponse{
		Status:        "ok",
		UptimeSeconds: int64(time.Since(s.startTime).Seconds()),
	}

	if err := writeJSON(w, http.StatusOK, resp); err != nil {
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
	}
}
