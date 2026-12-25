package health_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"goblues-pool/handler/health"
	"goblues-pool/internal/testutil"
)

func TestGet(t *testing.T) {
	app := testutil.NewApp(t)

	w := app.Do(t, http.MethodGet, "/api/v1/health", nil, "")

	assert.Equal(t, http.StatusOK, w.Code)
	var data health.Response
	testutil.Data(t, w, &data)
	assert.Equal(t, "ok", data.Status)
}
