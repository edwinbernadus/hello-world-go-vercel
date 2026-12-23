package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

type messageResponse struct {
	Message   string `json:"message"`
	Runtime   string `json:"runtime"`
	Path      string `json:"path"`
	Timestamp string `json:"timestamp"`
}

type healthResponse struct {
	Status string `json:"status"`
}

type errorResponse struct {
	Error string `json:"error"`
	Path  string `json:"path"`
}

// Handler is the Vercel serverless entrypoint for all API routes.
func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.URL.Path {
	case "/", "/api":
		writeJSON(w, http.StatusOK, messageResponse{
			Message:   "Hello, World!",
			Runtime:   "go",
			Path:      r.URL.Path,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	case "/api/hello":
		name := r.URL.Query().Get("name")
		if name == "" {
			name = "World"
		}
		writeJSON(w, http.StatusOK, messageResponse{
			Message:   "Hello, " + name + "!",
			Runtime:   "go",
			Path:      r.URL.Path,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	case "/api/health":
		writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
	default:
		writeJSON(w, http.StatusNotFound, errorResponse{
			Error: "not found",
			Path:  r.URL.Path,
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
