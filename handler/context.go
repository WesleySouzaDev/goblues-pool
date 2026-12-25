package handler

import "github.com/gin-gonic/gin"

// UserIDKey is the gin context key where the auth middleware stores the user ID.
const UserIDKey = "userID"

// SetUserID stores the authenticated user ID in the context.
func SetUserID(ctx *gin.Context, id uint) {
	ctx.Set(UserIDKey, id)
}

// GetUserID returns the authenticated user ID, if any.
func GetUserID(ctx *gin.Context) (uint, bool) {
	value, ok := ctx.Get(UserIDKey)
	if !ok {
		return 0, false
	}
	id, ok := value.(uint)
	return id, ok && id != 0
}
