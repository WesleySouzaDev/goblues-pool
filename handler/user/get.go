package user

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goblues-pool/handler"
	"goblues-pool/schemas"
)

// findCurrent loads the logged in user, answering the error itself when it fails.
func (h *Handler) findCurrent(ctx *gin.Context, op string) (*schemas.User, bool) {
	userID, ok := handler.GetUserID(ctx)
	if !ok {
		handler.SendError(ctx, http.StatusUnauthorized, "missing, invalid or expired token")
		return nil, false
	}

	var u schemas.User
	err := h.db.Where("id = ?", userID).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		handler.SendError(ctx, http.StatusNotFound, "user not found")
		return nil, false
	}
	if err != nil {
		handler.SendInternalError(ctx, op, err)
		return nil, false
	}
	return &u, true
}

// GetMe godoc
// @Summary      Get my profile
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  handler.SuccessResponse{data=schemas.UserResponse}
// @Failure      401  {object}  handler.ErrorResponse
// @Failure      404  {object}  handler.ErrorResponse
// @Failure      500  {object}  handler.ErrorResponse
// @Router       /users/me [get]
func (h *Handler) GetMe(ctx *gin.Context) {
	const op = "get-me"

	u, ok := h.findCurrent(ctx, op)
	if !ok {
		return
	}
	handler.SendSuccess(ctx, op, http.StatusOK, u.ToResponse())
}
