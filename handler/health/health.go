package health

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"goblues-pool/handler"
)

// Response is the body returned by the health check.
type Response struct {
	Status string `json:"status"`
}

// Get godoc
// @Summary      Health check
// @Description  Reports whether the API is up
// @Tags         health
// @Produce      json
// @Success      200  {object}  handler.SuccessResponse{data=health.Response}
// @Router       /health [get]
func Get(ctx *gin.Context) {
	handler.SendSuccess(ctx, "health", http.StatusOK, Response{Status: "ok"})
}
