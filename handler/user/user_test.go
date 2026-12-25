package user_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"goblues-pool/handler"
	"goblues-pool/internal/testutil"
	"goblues-pool/schemas"
)

const mePath = "/api/v1/users/me"

func TestGetMe(t *testing.T) {
	app := testutil.NewApp(t)
	token, id := app.RegisterUser(t, "ana@x.com")
	app.RegisterUser(t, "other@x.com")

	w := app.Do(t, http.MethodGet, mePath, nil, token)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var me schemas.UserResponse
	testutil.Data(t, w, &me)
	assert.Equal(t, id, me.ID)
	assert.Equal(t, "ana@x.com", me.Email)
	assert.NotContains(t, w.Body.String(), "assword")
}

func TestMe_RequiresToken(t *testing.T) {
	app := testutil.NewApp(t)

	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			w := app.Do(t, method, mePath, map[string]string{"name": "x"}, "")
			assert.Equal(t, http.StatusUnauthorized, w.Code)
		})
	}
}

func TestUpdateMe_NameAndEmail(t *testing.T) {
	app := testutil.NewApp(t)
	token, _ := app.RegisterUser(t, "ana@x.com")
	otherToken, _ := app.RegisterUser(t, "other@x.com")

	w := app.Do(t, http.MethodPut, mePath, map[string]string{"name": " Ana Silva ", "email": "NEW@x.com"}, token)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var me schemas.UserResponse
	testutil.Data(t, w, &me)
	assert.Equal(t, "Ana Silva", me.Name)
	assert.Equal(t, "new@x.com", me.Email)

	// the other user is untouched
	var other schemas.UserResponse
	testutil.Data(t, app.Do(t, http.MethodGet, mePath, nil, otherToken), &other)
	assert.Equal(t, "other@x.com", other.Email)
	assert.Equal(t, "Test User", other.Name)
}

func TestUpdateMe_Password(t *testing.T) {
	app := testutil.NewApp(t)
	token, _ := app.RegisterUser(t, "ana@x.com")

	wrong := app.Do(t, http.MethodPut, mePath, map[string]string{"currentPassword": "Wr0ng!pw", "newPassword": "N3w!passw"}, token)
	assert.Equal(t, http.StatusBadRequest, wrong.Code)

	ok := app.Do(t, http.MethodPut, mePath, map[string]string{"currentPassword": testutil.DefaultPassword, "newPassword": "N3w!passw"}, token)
	require.Equal(t, http.StatusOK, ok.Code, ok.Body.String())

	login := func(pw string) int {
		return app.Do(t, http.MethodPost, "/api/v1/auth/login", map[string]string{"email": "ana@x.com", "password": pw}, "").Code
	}
	assert.Equal(t, http.StatusUnauthorized, login(testutil.DefaultPassword))
	assert.Equal(t, http.StatusOK, login("N3w!passw"))
}

func TestUpdateMe_InvalidInput(t *testing.T) {
	app := testutil.NewApp(t)
	token, _ := app.RegisterUser(t, "ana@x.com")

	for name, body := range map[string]any{
		"malformed json":       "{",
		"empty body":           map[string]string{},
		"invalid email":        map[string]string{"email": "nope"},
		"password without old": map[string]string{"newPassword": "N3w!passw"},
	} {
		t.Run(name, func(t *testing.T) {
			w := app.Do(t, http.MethodPut, mePath, body, token)
			assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
		})
	}
}

func TestUpdateMe_EmailOfAnotherUser(t *testing.T) {
	app := testutil.NewApp(t)
	token, _ := app.RegisterUser(t, "ana@x.com")
	app.RegisterUser(t, "taken@x.com")

	w := app.Do(t, http.MethodPut, mePath, map[string]string{"email": "taken@x.com"}, token)

	assert.Equal(t, http.StatusConflict, w.Code)
	var resp handler.ErrorResponse
	testutil.Decode(t, w, &resp)
	assert.Equal(t, "email already registered", resp.Message)
}

func TestDeleteMe(t *testing.T) {
	app := testutil.NewApp(t)
	token, _ := app.RegisterUser(t, "ana@x.com")
	otherToken, _ := app.RegisterUser(t, "other@x.com")

	w := app.Do(t, http.MethodDelete, mePath, nil, token)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	assert.Equal(t, http.StatusUnauthorized, app.Do(t, http.MethodGet, mePath, nil, token).Code, "token of deleted user must stop working")
	assert.Equal(t, http.StatusOK, app.Do(t, http.MethodGet, mePath, nil, otherToken).Code, "other user is untouched")

	// the email can be reused after deletion
	app.RegisterUser(t, "ana@x.com")
}
