package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

const serviceName = "ServiceA"

// Response structs for JSON encoding
type HealthResponse struct {
	Status string `json:"status"`
}

type EchoResponse struct {
	Echo string `json:"echo"`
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

// echoHandler handles GET /echo?msg=<message>
func echoHandler(w http.ResponseWriter, r *http.Request) {
	msg := r.URL.Query().Get("msg")
	if msg == "" {
		http.Error(w, `{"error":"msg parameter is required"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(EchoResponse{Echo: msg})
}

func main() {
	// Register handlers with logging middleware
	http.HandleFunc("/health", loggingMiddleware(healthHandler))
	http.HandleFunc("/echo", loggingMiddleware(echoHandler))

	log.Printf("[%s] Starting server on :8080", serviceName)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("[%s] Failed to start server: %v", serviceName, err)
	}
}
