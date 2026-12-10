package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/luponetn/onrun/internal/config"
	"github.com/luponetn/onrun/internal/db"
	dbgen "github.com/luponetn/onrun/internal/db/generated"
	"github.com/luponetn/onrun/internal/logger"
	"github.com/luponetn/onrun/internal/server"
)

func main() {
	logger.Init()
	cfg := config.LoadConfig()

	pool, err := db.ConnectDatabase(context.Background(), cfg.DBUrl)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	queries := dbgen.New(pool)

	srv := server.New(cfg, pool, queries)
	srv.StartServer()
}
