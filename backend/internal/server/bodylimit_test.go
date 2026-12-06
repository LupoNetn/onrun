package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBodyLimitAllowsSmallPayloads(t *testing.T) {
	router := newTestEngine(BodyLimit(16))
	router.POST("/echo", func(c *gin.Context) {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.Data(http.StatusOK, "text/plain", body)
	})

	req := httptest.NewRequest(http.MethodPost, "/echo", bytes.NewBufferString("hello"))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.String() != "hello" {
		t.Fatalf("body = %q, want %q", rec.Body.String(), "hello")
	}
}

func TestBodyLimitRejectsOversizedContentLength(t *testing.T) {
	router := newTestEngine(BodyLimit(8))
	router.POST("/echo", func(c *gin.Context) {
		t.Fatal("handler should not run when Content-Length exceeds limit")
	})

	req := httptest.NewRequest(http.MethodPost, "/echo", bytes.NewBufferString("0123456789"))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode bodylimit response: %v", err)
	}
	if payload["error"] != "payload_too_large" {
		t.Errorf("error = %q, want %q", payload["error"], "payload_too_large")
	}
	if payload["max_bytes"] != float64(8) {
		t.Errorf("max_bytes = %v, want 8", payload["max_bytes"])
	}
}

func TestBodyLimitDefaultsWhenNonPositive(t *testing.T) {
	router := newTestEngine(BodyLimit(0))
	router.POST("/echo", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/echo", bytes.NewBufferString("ok"))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}
