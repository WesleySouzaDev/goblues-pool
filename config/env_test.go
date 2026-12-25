package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const validSecret = "0123456789abcdef0123456789abcdef"

func fakeGetenv(vars map[string]string) func(string) string {
	return func(key string) string { return vars[key] }
}

func validVars() map[string]string {
	return map[string]string{
		"JWT_SECRET":           validSecret,
		"CORS_ALLOWED_ORIGINS": "http://localhost:3000",
	}
}

func TestLoadEnv_Defaults(t *testing.T) {
	env, err := LoadEnv(fakeGetenv(validVars()))
	require.NoError(t, err)

	assert.Equal(t, "8080", env.Port)
	assert.Equal(t, "./db/main.db", env.DBPath)
	assert.Equal(t, []byte(validSecret), env.JWTSecret)
	assert.Equal(t, 24*time.Hour, env.JWTExpiresIn)
	assert.Equal(t, []string{"http://localhost:3000"}, env.CORSAllowedOrigins)
}

func TestLoadEnv_CustomValues(t *testing.T) {
	vars := validVars()
	vars["PORT"] = " 9090 "
	vars["DB_PATH"] = "/tmp/x.db"
	vars["JWT_EXPIRES_IN"] = "2h"
	vars["CORS_ALLOWED_ORIGINS"] = " http://a.com , https://b.com:8443 "

	env, err := LoadEnv(fakeGetenv(vars))
	require.NoError(t, err)

	assert.Equal(t, "9090", env.Port)
	assert.Equal(t, "/tmp/x.db", env.DBPath)
	assert.Equal(t, 2*time.Hour, env.JWTExpiresIn)
	assert.Equal(t, []string{"http://a.com", "https://b.com:8443"}, env.CORSAllowedOrigins)
}

func TestLoadEnv_Errors(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		wantErr string
	}{
		{"missing secret", "JWT_SECRET", "", "JWT_SECRET"},
		{"short secret", "JWT_SECRET", "short", "at least 32"},
		{"missing origins", "CORS_ALLOWED_ORIGINS", "", "CORS_ALLOWED_ORIGINS"},
		{"wildcard origin", "CORS_ALLOWED_ORIGINS", "*", "CORS_ALLOWED_ORIGINS"},
		{"only commas", "CORS_ALLOWED_ORIGINS", " , ,", "CORS_ALLOWED_ORIGINS"},
		{"bad duration", "JWT_EXPIRES_IN", "tomorrow", "JWT_EXPIRES_IN"},
		{"negative duration", "JWT_EXPIRES_IN", "-1h", "JWT_EXPIRES_IN"},
		{"bad port", "PORT", "abc", "PORT"},
		{"port out of range", "PORT", "70000", "PORT"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vars := validVars()
			vars[tt.key] = tt.value

			env, err := LoadEnv(fakeGetenv(vars))

			assert.Nil(t, env)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestParseOrigins(t *testing.T) {
	valid := []string{"http://localhost:3000", "https://app.goblues.com", "https://app.goblues.com/"}
	for _, origin := range valid {
		t.Run("valid "+origin, func(t *testing.T) {
			got, err := ParseOrigins(origin)
			require.NoError(t, err)
			assert.Equal(t, []string{origin}, got)
		})
	}

	invalid := []string{"", "*", "localhost:3000", "ftp://a.com", "http://", "http://a.com/path", "http://a.com?x=1", "http://u:p@a.com"}
	for _, origin := range invalid {
		t.Run("invalid "+origin, func(t *testing.T) {
			got, err := ParseOrigins(origin)
			assert.Error(t, err)
			assert.Nil(t, got)
		})
	}
}

func TestValueOrDefault(t *testing.T) {
	assert.Equal(t, "fallback", valueOrDefault("", "fallback"))
	assert.Equal(t, "value", valueOrDefault("value", "fallback"))
}
