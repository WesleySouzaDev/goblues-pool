package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDotEnv_MissingFileIsNotAnError(t *testing.T) {
	assert.NoError(t, loadDotEnv(filepath.Join(t.TempDir(), ".env")))
}

func TestLoadDotEnv_LoadsVariables(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	require.NoError(t, os.WriteFile(path, []byte("GOBLUES_TEST_VAR=from-file\n"), 0o600))
	t.Setenv("GOBLUES_TEST_VAR", "")
	require.NoError(t, os.Unsetenv("GOBLUES_TEST_VAR"))

	require.NoError(t, loadDotEnv(path))
	assert.Equal(t, "from-file", os.Getenv("GOBLUES_TEST_VAR"))
}

func TestLoadDotEnv_InvalidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	require.NoError(t, os.WriteFile(path, []byte("INVALID LINE WITHOUT EQUALS\n"), 0o600))

	assert.Error(t, loadDotEnv(path))
}

func TestLoad_Success(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("JWT_SECRET", validSecret)
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	t.Setenv("DB_PATH", filepath.Join(t.TempDir(), "app.db"))

	cfg, err := Load()
	require.NoError(t, err)

	assert.NotNil(t, cfg.DB)
	assert.Equal(t, []string{"http://localhost:3000"}, cfg.Env.CORSAllowedOrigins)
}

func TestLoad_MissingRequiredVar(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("JWT_SECRET", "")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")

	cfg, err := Load()

	assert.Nil(t, cfg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "JWT_SECRET")
}
