package server

//Main lesson i learnt from this file was that in golang we pass interfaces
//by value NOT as pointers.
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
	"github.com/luponetn/onrun/internal/auth"
	"github.com/luponetn/onrun/internal/config"
	dbgen "github.com/luponetn/onrun/internal/db/generated"
	"github.com/luponetn/onrun/internal/jwt"
)

type Server struct {
	router  *gin.Engine
	srv     *http.Server
	port    string
	cfg     *config.Config
	pool    *pgxpool.Pool
	queries dbgen.Querier
}

func New(cfg *config.Config, pool *pgxpool.Pool, queries dbgen.Querier, allowedOrigins ...string) *Server {
	port := ""
	if cfg != nil {
		port = cfg.Port
	}
	if strings.TrimSpace(port) == "" {
		port = "6060"
	}

	router := gin.Default()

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
		port:    port,
		cfg:     cfg,
		pool:    pool,
		queries: queries,
	}

	s.SetupRoutes()
	return s
}

func (s *Server) SetupRoutes() {
	s.router.GET("/health", func(c *gin.Context) {
		dbStatus := "up"
		if s.pool != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()
			if err := s.pool.Ping(ctx); err != nil {
				dbStatus = "down"
				c.JSON(http.StatusServiceUnavailable, gin.H{
					"status":    "degraded",
					"service":   "onrun-backend",
					"database":  dbStatus,
					"timestamp": time.Now().UTC().Format(time.RFC3339),
				})
				return
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"status":    "ok",
			"service":   "onrun-backend",
			"database":  dbStatus,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	// API v1 route group
	v1 := s.router.Group("/api/v1")
	{
		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "pong"})
		})

		if s.queries != nil && s.cfg != nil {
			jwtMgr := jwt.New(s.cfg.JWTAccessSecret, s.cfg.JWTRefreshSecret)
			authSvc := auth.NewService(s.queries, jwtMgr)
			authHandler := auth.NewHandler(authSvc)
			auth.NewRouter(authHandler, jwtMgr, v1).SetupRoutes()
		}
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
