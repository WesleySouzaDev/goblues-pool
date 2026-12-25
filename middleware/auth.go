package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goblues-pool/handler"
	"goblues-pool/schemas"
)

const unauthorized = "missing, invalid or expired token"

// Auth requires a valid bearer token whose user still exists, and stores
// the user ID in the context. On failure it answers 401 and aborts.
func Auth(db *gorm.DB, secret []byte) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		raw, ok := bearerToken(ctx.GetHeader("Authorization"))
		if !ok {
			abortUnauthorized(ctx)
			return
		}

		userID, err := handler.ParseToken(secret, raw)
		if err != nil {
			abortUnauthorized(ctx)
			return
		}

		err = db.Select("id").Where("id = ?", userID).First(&schemas.User{}).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			abortUnauthorized(ctx)
			return
		}
		if err != nil {
			handler.SendInternalError(ctx, "auth-middleware", err)
			ctx.Abort()
			return
		}

		handler.SetUserID(ctx, userID)
		ctx.Next()
	}
}

// bearerToken extracts the token from an "Authorization: Bearer <token>" header.
func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(strings.TrimSpace(header), " ")
	token = strings.TrimSpace(token)
	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return "", false
	}
	return token, true
}

func abortUnauthorized(ctx *gin.Context) {
	handler.SendError(ctx, http.StatusUnauthorized, unauthorized)
	ctx.Abort()
}
