package main

import (
	"github.com/luponetn/onrun/internal/config"
	"github.com/luponetn/onrun/internal/server"
)

func main() {
	cfg := config.LoadConfig()

	_ = server.New(cfg.Port)
	srv := server.New(cfg.Port)
	srv.StartServer()
}
