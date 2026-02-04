package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const serviceName = "ServiceB"

// Response structs for JSON encoding
type HealthResponse struct {
	Status string `json:"status"`
}

type CallEchoResponse struct {
	Service  string `json:"service"`
	Message  string `json:"message"`
	Upstream string `json:"upstream"`
	Latency  string `json:"latency"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Service string `json:"service"`
}

// EchoResponse from Service A
type EchoResponse struct {
	Echo string `json:"echo"`
}

// getServiceAURL returns the URL for Service A based on environment
func getServiceAURL() string {
	// When running in Docker, use the service name
	if host := os.Getenv("SERVICE_A_HOST"); host != "" {
		return fmt.Sprintf("http://%s:8080", host)
	}
	// Default to localhost for local development
	return "http://localhost:8080"
}

// loggingMiddleware logs each request with service name, endpoint, status, and latency
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer wrapper to capture status code
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next(rw, r)

		latency := time.Since(start)
		log.Printf("[%s] %s %s - Status: %d - Latency: %v",
			serviceName, r.Method, r.URL.Path, rw.statusCode, latency)
	}
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// healthHandler handles GET /health
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(HealthResponse{Status: "ok"})
}

// callEchoHandler handles GET /call-echo?msg=<message>
// It calls Service A's /echo endpoint with a timeout
func callEchoHandler(w http.ResponseWriter, r *http.Request) {
	msg := r.URL.Query().Get("msg")
	if msg == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error:   "msg parameter is required",
			Service: serviceName,
		})
		return
	}

	start := time.Now()

	// Create HTTP client with 2-second timeout
	client := &http.Client{
		Timeout: 2 * time.Second,
	}

	// Create request with context for timeout
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	serviceAURL := getServiceAURL()
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/echo?msg=%s", serviceAURL, msg), nil)
	if err != nil {
		log.Printf("[%s] ERROR: Failed to create request to Service A: %v", serviceName, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error:   "failed to create request to Service A",
			Service: serviceName,
		})
		return
	}

	// Call Service A
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[%s] ERROR: Service A is unavailable: %v", serviceName, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error:   fmt.Sprintf("Service A is unavailable: %v", err),
			Service: serviceName,
		})
		return
	}
	defer resp.Body.Close()

	// Read and parse response from Service A
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[%s] ERROR: Failed to read response from Service A: %v", serviceName, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error:   "failed to read response from Service A",
			Service: serviceName,
		})
		return
	}

	var echoResp EchoResponse
	if err := json.Unmarshal(body, &echoResp); err != nil {
		log.Printf("[%s] ERROR: Failed to parse response from Service A: %v", serviceName, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error:   "failed to parse response from Service A",
			Service: serviceName,
		})
		return
	}

	latency := time.Since(start)

	// Return combined response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(CallEchoResponse{
		Service:  serviceName,
		Message:  msg,
		Upstream: echoResp.Echo,
		Latency:  latency.String(),
	})
}

func main() {
	// Register handlers with logging middleware
	http.HandleFunc("/health", loggingMiddleware(healthHandler))
	http.HandleFunc("/call-echo", loggingMiddleware(callEchoHandler))

	log.Printf("[%s] Starting server on :8081", serviceName)
	log.Printf("[%s] Will connect to Service A at: %s", serviceName, getServiceAURL())
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatalf("[%s] Failed to start server: %v", serviceName, err)
	}
}
