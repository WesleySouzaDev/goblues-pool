package auth

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goblues-pool/handler"
	"goblues-pool/schemas"
)

const invalidCredentials = "invalid email or password"

// dummyHash is compared when the email does not exist, so both failure
// paths take about the same time and do not reveal registered emails.
var dummyHash, _ = handler.HashPassword("Dummy-password-1")

// Login godoc
// @Summary      Login
// @Description  Exchanges email and password for an access token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      auth.LoginRequest  true  "Credentials"
// @Success      200      {object}  handler.SuccessResponse{data=auth.Response}
// @Failure      400      {object}  handler.ErrorResponse
// @Failure      401      {object}  handler.ErrorResponse
// @Failure      500      {object}  handler.ErrorResponse
// @Router       /auth/login [post]
func (h *Handler) Login(ctx *gin.Context) {
	const op = "login"

	var req LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		handler.SendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Email = handler.NormalizeEmail(req.Email)
	if err := req.Validate(); err != nil {
		handler.SendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	var user schemas.User
	err := h.db.Where("email = ?", req.Email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		handler.CheckPassword(dummyHash, req.Password)
		handler.SendError(ctx, http.StatusUnauthorized, invalidCredentials)
		return
	}
	if err != nil {
		handler.SendInternalError(ctx, op, err)
		return
	}
	if !handler.CheckPassword(user.PasswordHash, req.Password) {
		handler.SendError(ctx, http.StatusUnauthorized, invalidCredentials)
		return
	}

	token, err := handler.GenerateToken(h.secret, user.ID, h.expiresIn, h.now())
	if err != nil {
		handler.SendInternalError(ctx, op, err)
		return
	}

	handler.SendSuccess(ctx, op, http.StatusOK, Response{Token: token, User: user.ToResponse()})
}
