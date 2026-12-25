package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goblues-pool/config"
	"goblues-pool/handler"
	"goblues-pool/middleware"
)

// New builds the HTTP engine with its middlewares and routes.
// CORS is registered before any route so preflight requests skip auth.
func New(env *config.Env, db *gorm.DB) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS(env.CORSAllowedOrigins))

	r.NoRoute(func(ctx *gin.Context) {
		handler.SendError(ctx, http.StatusNotFound, "route not found")
	})

	registerRoutes(r, env, db)
	return r
}
