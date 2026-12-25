package main

import (
	"os"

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

	r := router.New(cfg.Env, cfg.DB)
	logger.Infof("listening on :%s", cfg.Env.Port)
	if err := r.Run(":" + cfg.Env.Port); err != nil {
		logger.Errorf("server stopped: %v", err)
		os.Exit(1)
	}
}
