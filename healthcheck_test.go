package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func statusServer(t *testing.T, status int) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/health", r.URL.Path)
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestCheckHealth(t *testing.T) {
	client := &http.Client{Timeout: time.Second}

	assert.NoError(t, checkHealth(client, statusServer(t, http.StatusOK).URL+"/api/v1/health"))
	assert.ErrorContains(t, checkHealth(client, statusServer(t, http.StatusInternalServerError).URL+"/api/v1/health"), "500")

	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	assert.Error(t, checkHealth(client, closed.URL))
}

func envWithPort(port string) func(string) string {
	vars := map[string]string{
		"PORT":                 port,
		"JWT_SECRET":           "0123456789abcdef0123456789abcdef",
		"CORS_ALLOWED_ORIGINS": "http://localhost:3000",
	}
	return func(k string) string { return vars[k] }
}

func TestRunHealthcheck(t *testing.T) {
	u, err := url.Parse(statusServer(t, http.StatusOK).URL)
	require.NoError(t, err)
	assert.Equal(t, 0, runHealthcheck(envWithPort(u.Port())))

	u, err = url.Parse(statusServer(t, http.StatusServiceUnavailable).URL)
	require.NoError(t, err)
	assert.Equal(t, 1, runHealthcheck(envWithPort(u.Port())))
}

func TestRunHealthcheck_InvalidEnv(t *testing.T) {
	assert.Equal(t, 1, runHealthcheck(func(string) string { return "" }))
}
