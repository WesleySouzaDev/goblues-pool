// Package testutil builds a real router backed by a per-test SQLite database.
package testutil

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"goblues-pool/config"
	"goblues-pool/router"
)

// AllowedOrigin is the only CORS origin accepted by the test router.
const AllowedOrigin = "http://localhost:3000"

// App bundles the pieces a handler test needs.
type App struct {
	Router *gin.Engine
	DB     *gorm.DB
	Env    *config.Env
}

// NewEnv returns a valid Env pointing to a database inside t.TempDir().
func NewEnv(t *testing.T) *config.Env {
	t.Helper()
	return &config.Env{
		Port:               "8080",
		DBPath:             filepath.Join(t.TempDir(), "test.db"),
		JWTSecret:          []byte("test-secret-test-secret-test-secret"),
		JWTExpiresIn:       time.Hour,
		CORSAllowedOrigins: []string{AllowedOrigin},
	}
}

// NewApp creates the real router with its own database.
func NewApp(t *testing.T) *App {
	t.Helper()
	gin.SetMode(gin.TestMode)
	gin.DefaultWriter = io.Discard

	env := NewEnv(t)
	db, err := config.OpenSQLite(env.DBPath)
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	return &App{Router: router.New(env, db), DB: db, Env: env}
}

// Do sends a request with an optional JSON body and bearer token.
// A string body is sent as is, so tests can send malformed JSON.
func (a *App) Do(t *testing.T, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		reader = bytes.NewBufferString(b)
	default:
		raw, err := json.Marshal(b)
		require.NoError(t, err)
		reader = bytes.NewBuffer(raw)
	}

	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	a.Router.ServeHTTP(w, req)
	return w
}

// Decode unmarshals the response body into v.
func Decode(t *testing.T, w *httptest.ResponseRecorder, v any) {
	t.Helper()
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), v), "body: %s", w.Body.String())
}

// Data decodes the "data" field of a success response into v.
func Data(t *testing.T, w *httptest.ResponseRecorder, v any) {
	t.Helper()
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	Decode(t, w, &envelope)
	require.NoError(t, json.Unmarshal(envelope.Data, v), "data: %s", envelope.Data)
}

// DefaultPassword satisfies the password rules and is used by RegisterUser.
const DefaultPassword = "Str0ng!pw"

// RegisterUser creates an account through the real endpoint and returns its token and ID.
func (a *App) RegisterUser(t *testing.T, email string) (string, uint) {
	t.Helper()
	w := a.Do(t, http.MethodPost, "/api/v1/auth/register",
		map[string]string{"name": "Test User", "email": email, "password": DefaultPassword}, "")
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	var data struct {
		Token string `json:"token"`
		User  struct {
			ID uint `json:"id"`
		} `json:"user"`
	}
	Data(t, w, &data)
	return data.Token, data.User.ID
}
