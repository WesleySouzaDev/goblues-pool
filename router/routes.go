package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goblues-pool/config"
	"goblues-pool/handler/auth"
	"goblues-pool/handler/health"
)

func registerRoutes(r *gin.Engine, env *config.Env, db *gorm.DB) {
	v1 := r.Group("/api/v1")
	v1.GET("/health", health.Get)

	authHandler := auth.New(db, env.JWTSecret, env.JWTExpiresIn)
	authGroup := v1.Group("/auth")
	authGroup.POST("/register", authHandler.Register)
	authGroup.POST("/login", authHandler.Login)
}
