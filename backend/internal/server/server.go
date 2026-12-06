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
	router    *gin.Engine
	srv       *http.Server
	port      string
	cfg       *config.Config
	db        *pgxpool.Pool
	startedAt time.Time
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
	router.HandleMethodNotAllowed = true
	router.Use(
		gin.Recovery(),
		SlogLogger(),
		RequestID(),
		SecurityHeaders(),
		CORSMiddleware(allowedOrigins),
		BodyLimit(DefaultBodyLimit),
	)
	router.NoRoute(notFoundHandler)
	router.NoMethod(methodNotAllowedHandler)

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
		port:      port,
		cfg:       cfg,
		db:        db,
		startedAt: time.Now(),
	}

	s.SetupRoutes()
	return s
}

func (s *Server) SetupRoutes() {
	s.router.GET("/health", s.healthHandler)

	// API v1 route group
	v1 := s.router.Group("/api/v1")
	{
		v1.GET("/ping", pingHandler)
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
