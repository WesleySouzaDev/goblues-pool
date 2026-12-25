package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestContext() (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(w)
	return ctx, w
}

func TestSendError(t *testing.T) {
	ctx, w := newTestContext()

	SendError(ctx, http.StatusBadRequest, "bad")

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"message":"bad","code":400}`, w.Body.String())
}

func TestSendInternalError_HidesDetail(t *testing.T) {
	ctx, w := newTestContext()

	SendInternalError(ctx, "create-user", errors.New("db exploded"))

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.JSONEq(t, `{"message":"internal server error","code":500}`, w.Body.String())
	assert.NotContains(t, w.Body.String(), "db exploded")
}

func TestSendSuccess(t *testing.T) {
	ctx, w := newTestContext()

	SendSuccess(ctx, "create-product", http.StatusCreated, map[string]int{"id": 1})

	assert.Equal(t, http.StatusCreated, w.Code)
	var body SuccessResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "operation from handler create-product successful", body.Message)
	assert.Equal(t, map[string]any{"id": float64(1)}, body.Data)
}

func TestErrParamIsRequired(t *testing.T) {
	err := ErrParamIsRequired("name", "string")
	assert.EqualError(t, err, "param: name (type: string) is required.")
}
