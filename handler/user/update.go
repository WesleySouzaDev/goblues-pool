package user

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goblues-pool/handler"
)

// UpdateMe godoc
// @Summary      Update my profile
// @Description  Updates name, email and/or password. Changing the password requires currentPassword.
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      user.UpdateRequest  true  "Fields to change"
// @Success      200      {object}  handler.SuccessResponse{data=schemas.UserResponse}
// @Failure      400      {object}  handler.ErrorResponse
// @Failure      401      {object}  handler.ErrorResponse
// @Failure      404      {object}  handler.ErrorResponse
// @Failure      409      {object}  handler.ErrorResponse
// @Failure      500      {object}  handler.ErrorResponse
// @Router       /users/me [put]
func (h *Handler) UpdateMe(ctx *gin.Context) {
	const op = "update-me"

	var req UpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		handler.SendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Normalize()
	if err := req.Validate(); err != nil {
		handler.SendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	u, ok := h.findCurrent(ctx, op)
	if !ok {
		return
	}

	if req.NewPassword != nil {
		if !handler.CheckPassword(u.PasswordHash, *req.CurrentPassword) {
			handler.SendError(ctx, http.StatusBadRequest, "param: currentPassword (type: string) is incorrect.")
			return
		}
		hash, err := handler.HashPassword(*req.NewPassword)
		if err != nil {
			handler.SendInternalError(ctx, op, err)
			return
		}
		u.PasswordHash = hash
	}
	if req.Name != nil {
		u.Name = *req.Name
	}
	if req.Email != nil {
		u.Email = *req.Email
	}

	if err := h.db.Save(u).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			handler.SendError(ctx, http.StatusConflict, "email already registered")
			return
		}
		handler.SendInternalError(ctx, op, err)
		return
	}

	handler.SendSuccess(ctx, op, http.StatusOK, u.ToResponse())
}
