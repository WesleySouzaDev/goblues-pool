package testutil

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEnv(t *testing.T) {
	env := NewEnv(t)

	assert.GreaterOrEqual(t, len(env.JWTSecret), 32)
	assert.Equal(t, []string{AllowedOrigin}, env.CORSAllowedOrigins)
	assert.Contains(t, env.DBPath, "test.db")
}

func TestNewApp_DoAndDecode(t *testing.T) {
	app := NewApp(t)
	require.NotNil(t, app.DB)

	var gotAuth, gotType, gotBody string
	app.Router.POST("/echo", func(ctx *gin.Context) {
		gotAuth = ctx.GetHeader("Authorization")
		gotType = ctx.GetHeader("Content-Type")
		raw, _ := ctx.GetRawData()
		gotBody = string(raw)
		ctx.JSON(http.StatusOK, gin.H{"data": gin.H{"ok": true}})
	})

	w := app.Do(t, http.MethodPost, "/echo", map[string]string{"a": "b"}, "tok")
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "Bearer tok", gotAuth)
	assert.Equal(t, "application/json", gotType)
	assert.JSONEq(t, `{"a":"b"}`, gotBody)

	var data struct {
		OK bool `json:"ok"`
	}
	Data(t, w, &data)
	assert.True(t, data.OK)

	app.Do(t, http.MethodPost, "/echo", "{raw", "")
	assert.Equal(t, "{raw", gotBody)
	assert.Empty(t, gotAuth)

	var envelope map[string]any
	Decode(t, app.Do(t, http.MethodPost, "/echo", nil, ""), &envelope)
	assert.Contains(t, envelope, "data")
}

func TestRegisterUser(t *testing.T) {
	app := NewApp(t)

	token, id := app.RegisterUser(t, "helper@x.com")

	assert.NotEmpty(t, token)
	assert.NotZero(t, id)
	w := app.Do(t, http.MethodPost, "/api/v1/auth/login",
		map[string]string{"email": "helper@x.com", "password": DefaultPassword}, "")
	assert.Equal(t, http.StatusOK, w.Code)
}
