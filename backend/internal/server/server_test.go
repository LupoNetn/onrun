package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServerWiresMiddlewareAndFallbacks(t *testing.T) {
	srv := newTestServer(t)

	t.Run("sets request id and security headers on health", func(t *testing.T) {
		rec := httptest.NewRecorder()
		srv.router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if rec.Header().Get(RequestIDHeader) == "" {
			t.Errorf("expected %s header to be set", RequestIDHeader)
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("X-Content-Type-Options = %q, want %q", got, "nosniff")
		}
		if got := rec.Header().Get("Access-Control-Expose-Headers"); got != RequestIDHeader {
			t.Errorf("Access-Control-Expose-Headers = %q, want %q", got, RequestIDHeader)
		}
	})

	t.Run("returns JSON 404 for unknown routes", func(t *testing.T) {
		rec := httptest.NewRecorder()
		srv.router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/does-not-exist", nil))

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode 404 body: %v", err)
		}
		if body["error"] != "not_found" {
			t.Errorf("error = %q, want %q", body["error"], "not_found")
		}
	})

	t.Run("returns JSON 405 for unsupported methods", func(t *testing.T) {
		rec := httptest.NewRecorder()
		srv.router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/health", nil))

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode 405 body: %v", err)
		}
		if body["error"] != "method_not_allowed" {
			t.Errorf("error = %q, want %q", body["error"], "method_not_allowed")
		}
	})

	t.Run("enforces default body limit on wired router", func(t *testing.T) {
		oversized := bytes.Repeat([]byte("a"), int(DefaultBodyLimit)+1)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ping", bytes.NewReader(oversized))
		rec := httptest.NewRecorder()
		srv.router.ServeHTTP(rec, req)

		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
		}
	})
}
