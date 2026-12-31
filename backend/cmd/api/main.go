package main

import (
	"log"
	"os"

	"github.com/BekbolatSE2403/EMIS/backend/internal/platform/config"
	"github.com/BekbolatSE2403/EMIS/backend/internal/platform/httpserver"
	"github.com/BekbolatSE2403/EMIS/backend/internal/platform/logger"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}
	appLog := logger.New(cfg.AppEnv)

	server := httpserver.New(cfg.HTTPAddr)

	appLog.Info("EMIS Backend starting", "ADDR", cfg.HTTPAddr, "ENV", cfg.AppEnv)

	if err := server.Start(); err != nil {
		appLog.Error("server failed", "error", err)
		os.Exit(1)
	}

}
