package main

import (
	"github.com/luponetn/onrun/internal/config"
	"github.com/luponetn/onrun/internal/server"
)

func main() {
	cfg := config.LoadConfig()
	r := server.CreateRouter()
	server.SetupRoutes(r)
	server.StartServer(r, cfg.Port)
}
