package router_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"goblues-pool/internal/testutil"
)

func TestNew_UnknownRouteReturnsJSON404(t *testing.T) {
	app := testutil.NewApp(t)

	w := app.Do(t, http.MethodGet, "/api/v1/nope", nil, "")

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.JSONEq(t, `{"message":"route not found","code":404}`, w.Body.String())
}

func TestNew_RegistersHealth(t *testing.T) {
	app := testutil.NewApp(t)

	w := app.Do(t, http.MethodGet, "/api/v1/health", nil, "")

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestNew_ServesSwagger(t *testing.T) {
	app := testutil.NewApp(t)

	assert.Equal(t, http.StatusOK, app.Do(t, http.MethodGet, "/swagger/index.html", nil, "").Code)

	w := app.Do(t, http.MethodGet, "/swagger/doc.json", nil, "")
	assert.Equal(t, http.StatusOK, w.Code)
	for _, path := range []string{"/health", "/auth/register", "/auth/login", "/users/me", "BearerAuth"} {
		assert.Contains(t, w.Body.String(), path)
	}
}
