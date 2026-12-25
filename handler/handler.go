package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"goblues-pool/config"
)

var logger = config.GetLogger("handler")

// ErrorResponse is the body of every error response.
type ErrorResponse struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// SuccessResponse is the body of every success response.
type SuccessResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// SendError writes an ErrorResponse with the given status code.
func SendError(ctx *gin.Context, code int, msg string) {
	ctx.JSON(code, ErrorResponse{Message: msg, Code: code})
}

// SendInternalError logs the real error and answers a generic 500.
func SendInternalError(ctx *gin.Context, op string, err error) {
	logger.Errorf("%s: %v", op, err)
	SendError(ctx, http.StatusInternalServerError, "internal server error")
}

// SendSuccess writes a SuccessResponse for the operation op.
func SendSuccess(ctx *gin.Context, op string, code int, data any) {
	ctx.JSON(code, SuccessResponse{
		Message: fmt.Sprintf("operation from handler %s successful", op),
		Data:    data,
	})
}

// ErrParamIsRequired builds the error used when a required field is missing.
func ErrParamIsRequired(name, typ string) error {
	return fmt.Errorf("param: %s (type: %s) is required.", name, typ)
}
