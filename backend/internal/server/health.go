package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Version is the reported build version. Override it at build time with
// -ldflags "-X github.com/luponetn/onrun/internal/server.Version=<value>".
var Version = "dev"

const serviceName = "onrun-backend"

// healthResponse is the payload returned by the health probe.
type healthResponse struct {
	Status        string `json:"status"`
	Service       string `json:"service"`
	Version       string `json:"version"`
	Database      string `json:"db"`
	UptimeSeconds int64  `json:"uptime_seconds"`
	Timestamp     string `json:"timestamp"`
}

// healthHandler reports liveness as well as database reachability. A failing
// ping degrades the response so load balancers can pull the instance out.
func (s *Server) healthHandler(c *gin.Context) {
	dbStatus := "up"
	status := "ok"
	statusCode := http.StatusOK

	if s.db != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := s.db.Ping(ctx); err != nil {
			slog.Error("Health check database ping failed", "error", err)
			dbStatus = "down"
			status = "degraded"
			statusCode = http.StatusServiceUnavailable
		}
	}

	c.JSON(statusCode, healthResponse{
		Status:        status,
		Service:       serviceName,
		Version:       Version,
		Database:      dbStatus,
		UptimeSeconds: s.uptimeSeconds(),
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	})
}

// uptimeSeconds reports how long this instance has been serving traffic.
func (s *Server) uptimeSeconds() int64 {
	if s.startedAt.IsZero() {
		return 0
	}
	return int64(time.Since(s.startedAt).Seconds())
}

// pingHandler is a cheap liveness probe for the versioned API group.
func pingHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message":    "pong",
		"request_id": RequestIDFromContext(c),
	})
}
