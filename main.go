package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"goblues-pool/config"
	"goblues-pool/router"
)

// @title                       GoBlues Pool API
// @version                     1.0
// @description                 SaaS API for pool cleaning professionals.
// @BasePath                    /api/v1
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Type "Bearer" followed by a space and the JWT token.
func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(runHealthcheck(os.Getenv))
	}

	logger := config.GetLogger("main")

	cfg, err := config.Load()
	if err != nil {
		logger.Errorf("failed to load config: %v", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Env.Port,
		Handler:           router.New(cfg.Env, cfg.DB),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Infof("listening on :%s", cfg.Env.Port)
	if err := serve(ctx, srv, 10*time.Second); err != nil {
		logger.Errorf("server stopped: %v", err)
		os.Exit(1)
	}

	if sqlDB, err := cfg.DB.DB(); err == nil {
		_ = sqlDB.Close()
	}
	logger.Infof("server stopped gracefully")
}
