package main

import (
	"os"

	"goblues-pool/config"
	"goblues-pool/router"
)

func main() {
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
