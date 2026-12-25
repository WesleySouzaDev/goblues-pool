package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goblues-pool/handler"
	"goblues-pool/schemas"
)

// Register godoc
// @Summary      Register
// @Description  Creates an account and returns an access token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      auth.RegisterRequest  true  "Account data"
// @Success      201      {object}  handler.SuccessResponse{data=auth.Response}
// @Failure      400      {object}  handler.ErrorResponse
// @Failure      409      {object}  handler.ErrorResponse
// @Failure      500      {object}  handler.ErrorResponse
// @Router       /auth/register [post]
func (h *Handler) Register(ctx *gin.Context) {
	const op = "register"

	var req RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		handler.SendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Normalize()
	if err := req.Validate(); err != nil {
		handler.SendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	hash, err := handler.HashPassword(req.Password)
	if err != nil {
		handler.SendInternalError(ctx, op, err)
		return
	}

	user := schemas.User{Name: req.Name, Email: req.Email, PasswordHash: hash}
	if err := h.db.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			handler.SendError(ctx, http.StatusConflict, "email already registered")
			return
		}
		handler.SendInternalError(ctx, op, err)
		return
	}

	token, err := handler.GenerateToken(h.secret, user.ID, h.expiresIn, h.now())
	if err != nil {
		handler.SendInternalError(ctx, op, err)
		return
	}

	handler.SendSuccess(ctx, op, http.StatusCreated, Response{Token: token, User: user.ToResponse()})
}
