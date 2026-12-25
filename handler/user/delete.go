package user

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"goblues-pool/handler"
)

// DeleteMe godoc
// @Summary      Delete my account
// @Description  Soft deletes the account; the email becomes available again.
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  handler.SuccessResponse
// @Failure      401  {object}  handler.ErrorResponse
// @Failure      404  {object}  handler.ErrorResponse
// @Failure      500  {object}  handler.ErrorResponse
// @Router       /users/me [delete]
func (h *Handler) DeleteMe(ctx *gin.Context) {
	const op = "delete-me"

	u, ok := h.findCurrent(ctx, op)
	if !ok {
		return
	}
	if err := h.db.Delete(u).Error; err != nil {
		handler.SendInternalError(ctx, op, err)
		return
	}
	handler.SendSuccess(ctx, op, http.StatusOK, nil)
}
