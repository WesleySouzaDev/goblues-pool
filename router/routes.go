package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goblues-pool/config"
	"goblues-pool/handler/health"
)

func registerRoutes(r *gin.Engine, env *config.Env, db *gorm.DB) {
	_ = env
	_ = db

	v1 := r.Group("/api/v1")
	v1.GET("/health", health.Get)
}
