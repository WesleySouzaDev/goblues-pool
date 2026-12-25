package middleware_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goblues-pool/handler"
	"goblues-pool/internal/testutil"
	"goblues-pool/middleware"
	"goblues-pool/schemas"
)

// protectedApp mounts a probe route behind the real Auth middleware.
func protectedApp(t *testing.T) (*testutil.App, *uint) {
	app := testutil.NewApp(t)
	var seen uint
	app.Router.GET("/probe", middleware.Auth(app.DB, app.Env.JWTSecret), func(ctx *gin.Context) {
		seen, _ = handler.GetUserID(ctx)
		ctx.Status(http.StatusOK)
	})
	return app, &seen
}

func createUser(t *testing.T, app *testutil.App) schemas.User {
	u := schemas.User{Name: "Ana", Email: "ana@x.com", PasswordHash: "x"}
	require.NoError(t, app.DB.Create(&u).Error)
	return u
}

func token(t *testing.T, app *testutil.App, id uint, ttl time.Duration) string {
	raw, err := handler.GenerateToken(app.Env.JWTSecret, id, ttl, time.Now())
	require.NoError(t, err)
	return raw
}

func TestAuth_ValidToken(t *testing.T) {
	app, seen := protectedApp(t)
	u := createUser(t, app)

	w := app.Do(t, http.MethodGet, "/probe", nil, token(t, app, u.ID, time.Hour))

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, u.ID, *seen)
}

func TestAuth_Rejects(t *testing.T) {
	app, seen := protectedApp(t)
	u := createUser(t, app)
	deleted := schemas.User{Name: "Del", Email: "del@x.com", PasswordHash: "x"}
	require.NoError(t, app.DB.Create(&deleted).Error)
	require.NoError(t, app.DB.Delete(&deleted).Error)

	tests := map[string]string{
		"no token":     "",
		"garbage":      "garbage",
		"expired":      token(t, app, u.ID, -time.Minute),
		"unknown user": token(t, app, 9999, time.Hour),
		"deleted user": token(t, app, deleted.ID, time.Hour),
	}
	for name, tok := range tests {
		t.Run(name, func(t *testing.T) {
			*seen = 0
			w := app.Do(t, http.MethodGet, "/probe", nil, tok)

			assert.Equal(t, http.StatusUnauthorized, w.Code)
			assert.JSONEq(t, `{"message":"missing, invalid or expired token","code":401}`, w.Body.String())
			assert.Zero(t, *seen, "handler must not run")
		})
	}
}
