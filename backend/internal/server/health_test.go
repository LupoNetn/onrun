package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/luponetn/onrun/internal/config"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	return New(&config.Config{Port: "6060", AppEnv: "test"}, nil)
}

func TestHealthHandlerWithoutDatabase(t *testing.T) {
	srv := newTestServer(t)
	rec := httptest.NewRecorder()
	srv.router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body healthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode health response: %v", err)
	}

	if body.Status != "ok" {
		t.Errorf("status = %q, want %q", body.Status, "ok")
	}
	if body.Service != serviceName {
		t.Errorf("service = %q, want %q", body.Service, serviceName)
	}
	if body.Database != "up" {
		t.Errorf("db = %q, want %q", body.Database, "up")
	}
	if body.Version != Version {
		t.Errorf("version = %q, want %q", body.Version, Version)
	}
	if body.UptimeSeconds < 0 {
		t.Errorf("uptime_seconds = %d, want a non negative value", body.UptimeSeconds)
	}
	if _, err := time.Parse(time.RFC3339, body.Timestamp); err != nil {
		t.Errorf("timestamp %q is not RFC3339: %v", body.Timestamp, err)
	}
}

func TestPingEndpoint(t *testing.T) {
	srv := newTestServer(t)
	rec := httptest.NewRecorder()
	srv.router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode ping response: %v", err)
	}
	if body["message"] != "pong" {
		t.Errorf("message = %q, want %q", body["message"], "pong")
	}
}

func TestUptimeSecondsForUnstartedServer(t *testing.T) {
	if got := (&Server{}).uptimeSeconds(); got != 0 {
		t.Fatalf("uptimeSeconds() = %d, want 0 for a zero valued server", got)
	}
}

func TestNewFallsBackToDefaultPort(t *testing.T) {
	gin.SetMode(gin.TestMode)

	if got := New(nil, nil).port; got != "6060" {
		t.Fatalf("port = %q, want %q", got, "6060")
	}
	if got := New(&config.Config{Port: "   "}, nil).port; got != "6060" {
		t.Fatalf("port = %q, want %q for a blank configured port", got, "6060")
	}
	if got := New(&config.Config{Port: "8080"}, nil).port; got != "8080" {
		t.Fatalf("port = %q, want %q", got, "8080")
	}
}
