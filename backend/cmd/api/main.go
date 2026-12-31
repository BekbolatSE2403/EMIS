package main

import (
	"log"

	"github.com/BekbolatSE2403/EMIS/backend/internal/platform/config"
	"github.com/BekbolatSE2403/EMIS/backend/internal/platform/httpserver"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}

	server := httpserver.New(cfg.HTTPAddr)

	log.Printf("EMIS Backend starting on %s (%s)", cfg.HTTPAddr, cfg.AppEnv)

	if err := server.Start(); err != nil {
		log.Fatal(err)
	}
}
