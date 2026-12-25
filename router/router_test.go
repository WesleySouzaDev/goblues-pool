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
