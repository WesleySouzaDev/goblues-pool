package auth_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goblues-pool/handler"
	"goblues-pool/handler/auth"
	"goblues-pool/internal/testutil"
	"goblues-pool/schemas"
)

const (
	registerPath = "/api/v1/auth/register"
	loginPath    = "/api/v1/auth/login"
	password     = "Str0ng!pw"
)

func registerBody(email string) map[string]string {
	return map[string]string{"name": "Ana", "email": email, "password": password}
}

func TestRegister_Success(t *testing.T) {
	app := testutil.NewApp(t)

	w := app.Do(t, http.MethodPost, registerPath, registerBody("  Ana@GoBlues.com "), "")

	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	assert.NotContains(t, w.Body.String(), "password")
	assert.NotContains(t, w.Body.String(), "Hash")

	var resp auth.Response
	testutil.Data(t, w, &resp)
	assert.Equal(t, "ana@goblues.com", resp.User.Email)
	assert.Equal(t, "Ana", resp.User.Name)

	id, err := handler.ParseToken(app.Env.JWTSecret, resp.Token)
	require.NoError(t, err)
	assert.Equal(t, resp.User.ID, id)

	var stored schemas.User
	require.NoError(t, app.DB.Where("id = ?", resp.User.ID).First(&stored).Error)
	assert.NotEqual(t, password, stored.PasswordHash)
	assert.True(t, handler.CheckPassword(stored.PasswordHash, password))
}

func TestRegister_InvalidInput(t *testing.T) {
	app := testutil.NewApp(t)

	tests := map[string]any{
		"malformed json": "{not json",
		"missing name":   map[string]string{"email": "a@b.com", "password": password},
		"invalid email":  registerBody("not-an-email"),
		"weak password":  map[string]string{"name": "Ana", "email": "a@b.com", "password": "123"},
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			w := app.Do(t, http.MethodPost, registerPath, body, "")

			assert.Equal(t, http.StatusBadRequest, w.Code)
			var resp handler.ErrorResponse
			testutil.Decode(t, w, &resp)
			assert.Equal(t, http.StatusBadRequest, resp.Code)
			assert.NotEmpty(t, resp.Message)
		})
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	app := testutil.NewApp(t)
	require.Equal(t, http.StatusCreated, app.Do(t, http.MethodPost, registerPath, registerBody("a@b.com"), "").Code)

	w := app.Do(t, http.MethodPost, registerPath, registerBody("A@B.com"), "")

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.JSONEq(t, `{"message":"email already registered","code":409}`, w.Body.String())
}

func TestLogin_Success(t *testing.T) {
	app := testutil.NewApp(t)
	require.Equal(t, http.StatusCreated, app.Do(t, http.MethodPost, registerPath, registerBody("a@b.com"), "").Code)

	w := app.Do(t, http.MethodPost, loginPath, map[string]string{"email": " A@B.com", "password": password}, "")

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp auth.Response
	testutil.Data(t, w, &resp)
	assert.Equal(t, "a@b.com", resp.User.Email)
	id, err := handler.ParseToken(app.Env.JWTSecret, resp.Token)
	require.NoError(t, err)
	assert.Equal(t, resp.User.ID, id)
}

func TestLogin_WrongPasswordAndUnknownEmailLookTheSame(t *testing.T) {
	app := testutil.NewApp(t)
	require.Equal(t, http.StatusCreated, app.Do(t, http.MethodPost, registerPath, registerBody("a@b.com"), "").Code)

	wrongPassword := app.Do(t, http.MethodPost, loginPath, map[string]string{"email": "a@b.com", "password": "Wr0ng!pw"}, "")
	unknownEmail := app.Do(t, http.MethodPost, loginPath, map[string]string{"email": "x@b.com", "password": password}, "")

	assert.Equal(t, http.StatusUnauthorized, wrongPassword.Code)
	assert.Equal(t, http.StatusUnauthorized, unknownEmail.Code)
	assert.Equal(t, wrongPassword.Body.String(), unknownEmail.Body.String())
}

func TestLogin_InvalidInput(t *testing.T) {
	app := testutil.NewApp(t)

	for name, body := range map[string]any{
		"malformed json":   "[",
		"missing email":    map[string]string{"password": password},
		"missing password": map[string]string{"email": "a@b.com"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, http.StatusBadRequest, app.Do(t, http.MethodPost, loginPath, body, "").Code)
		})
	}
}
