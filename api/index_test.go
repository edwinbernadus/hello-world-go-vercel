package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	tests := []struct {
		name       string
		target     string
		wantStatus int
		wantField  string
		wantValue  string
	}{
		{
			name:       "root path",
			target:     "/",
			wantStatus: http.StatusOK,
			wantField:  "message",
			wantValue:  "Hello, World!",
		},
		{
			name:       "api root path",
			target:     "/api",
			wantStatus: http.StatusOK,
			wantField:  "message",
			wantValue:  "Hello, World!",
		},
		{
			name:       "hello default",
			target:     "/api/hello",
			wantStatus: http.StatusOK,
			wantField:  "message",
			wantValue:  "Hello, World!",
		},
		{
			name:       "hello with name",
			target:     "/api/hello?name=Edwin",
			wantStatus: http.StatusOK,
			wantField:  "message",
			wantValue:  "Hello, Edwin!",
		},
		{
			name:       "health check",
			target:     "/api/health",
			wantStatus: http.StatusOK,
			wantField:  "status",
			wantValue:  "ok",
		},
		{
			name:       "unknown path",
			target:     "/unknown",
			wantStatus: http.StatusNotFound,
			wantField:  "error",
			wantValue:  "not found",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.target, nil)
			rec := httptest.NewRecorder()

			Handler(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}

			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", ct)
			}

			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
			}

			if got, _ := body[tc.wantField].(string); got != tc.wantValue {
				t.Fatalf("body[%q] = %q, want %q", tc.wantField, got, tc.wantValue)
			}
		})
	}
}
