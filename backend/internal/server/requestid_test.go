package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestIDGeneratesWhenMissing(t *testing.T) {
	router := newTestEngine(RequestID())
	var ctxID string
	router.GET("/ping", func(c *gin.Context) {
		ctxID = RequestIDFromContext(c)
		c.Status(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ping", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	headerID := rec.Header().Get(RequestIDHeader)
	if len(headerID) != 32 {
		t.Fatalf("generated %s = %q (len %d), want 32-char hex string", RequestIDHeader, headerID, len(headerID))
	}
	if ctxID != headerID {
		t.Fatalf("RequestIDFromContext() = %q, want %q", ctxID, headerID)
	}
}

func TestRequestIDPreservesIncomingHeader(t *testing.T) {
	router := newTestEngine(RequestID())
	var ctxID string
	router.GET("/ping", func(c *gin.Context) {
		ctxID = RequestIDFromContext(c)
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set(RequestIDHeader, "  trace-abc-123  ")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if got := rec.Header().Get(RequestIDHeader); got != "trace-abc-123" {
		t.Fatalf("%s = %q, want %q", RequestIDHeader, got, "trace-abc-123")
	}
	if ctxID != "trace-abc-123" {
		t.Fatalf("RequestIDFromContext() = %q, want %q", ctxID, "trace-abc-123")
	}
}
