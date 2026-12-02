package server

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/luponetn/onrun/internal/config"
)

type Server struct {
	router *gin.Engine
	srv    *http.Server
	port   string
	cfg    *config.Config
	db     *pgxpool.Pool
}

func New(cfg *config.Config, db *pgxpool.Pool, allowedOrigins ...string) *Server {
	port := ""
	if cfg != nil {
		port = cfg.Port
	}
	if strings.TrimSpace(port) == "" {
		port = "6060"
	}

	router := gin.New()
	router.Use(gin.Recovery(), SlogLogger(), CORSMiddleware(allowedOrigins))

	s := &Server{
		router: router,
		srv: &http.Server{
			Addr:              ":" + port,
			ReadTimeout:       10 * time.Second,
			ReadHeaderTimeout: 10 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       10 * time.Second,
			Handler:           router,
		},
		port: port,
		cfg:  cfg,
		db:   db,
	}

	s.SetupRoutes()
	return s
}

func (s *Server) SetupRoutes() {
	s.router.GET("/health", func(c *gin.Context) {
		dbStatus := "up"
		statusCode := http.StatusOK
		status := "ok"

		if s.db != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()
			if err := s.db.Ping(ctx); err != nil {
				slog.Error("Health check database ping failed", "error", err)
				dbStatus = "down"
				statusCode = http.StatusServiceUnavailable
				status = "degraded"
			}
		}

		c.JSON(statusCode, gin.H{
			"status":    status,
			"service":   "onrun-backend",
			"db":        dbStatus,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	// API v1 route group
	v1 := s.router.Group("/api/v1")
	{
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "pong"})
		})
	}
}

func (s *Server) StartServer() {
	go func() {
		slog.Info("Server starting", "port", s.port)
		if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}
	slog.Info("Server exited gracefully")
}
