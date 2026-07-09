package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// ErrorResponse is the JSON body returned for 4xx/5xx responses.
type ErrorResponse struct {
	Code        int    `json:"code"`
	Message     string `json:"message"`
	Description string `json:"description,omitempty"`
}

// writeJSON writes v as JSON with the given HTTP status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writeJSON encode error: %v", err)
	}
}

// writeError writes a JSON ErrorResponse with the given status code.
func writeError(w http.ResponseWriter, status int, message, description string) {
	writeJSON(w, status, ErrorResponse{
		Code:        status,
		Message:     message,
		Description: description,
	})
}

// helloHandler handles GET /hello — returns a greeting message.
func helloHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"message": "Hello, World!"})
}

// healthHandler handles GET /health — liveness/readiness probe.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// notFoundHandler is the catch-all for any unregistered route.
func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "Not Found", "The requested resource was not found")
}

// recoveryMiddleware catches panics and returns a JSON 500 response.
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("recovered panic: %v", rec)
				writeError(w, http.StatusInternalServerError, "Internal Server Error", "An unexpected error occurred")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /hello", helloHandler)
	mux.HandleFunc("GET /health", healthHandler)

	// Catch-all: any path not matched above returns 404 JSON.
	mux.HandleFunc("/", notFoundHandler)

	handler := recoveryMiddleware(mux)

	log.Println("listening on :9090")
	log.Fatal(http.ListenAndServe(":9090", handler))
}
