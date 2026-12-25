package handler

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testSecret = []byte("test-secret-test-secret-test-secret")

func TestGenerateAndParseToken(t *testing.T) {
	now := time.Now()
	raw, err := GenerateToken(testSecret, 42, time.Hour, now)
	require.NoError(t, err)

	id, err := ParseToken(testSecret, raw)
	require.NoError(t, err)
	assert.Equal(t, uint(42), id)

	claims := &jwt.RegisteredClaims{}
	_, _, err = jwt.NewParser().ParseUnverified(raw, claims)
	require.NoError(t, err)
	assert.Equal(t, "42", claims.Subject)
	assert.Equal(t, now.Unix(), claims.IssuedAt.Unix())
	assert.Equal(t, now.Add(time.Hour).Unix(), claims.ExpiresAt.Unix())
}

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.Claims) string {
	t.Helper()
	raw, err := jwt.NewWithClaims(method, claims).SignedString(key)
	require.NoError(t, err)
	return raw
}

func TestParseToken_Rejects(t *testing.T) {
	future := jwt.NewNumericDate(time.Now().Add(time.Hour))
	past := jwt.NewNumericDate(time.Now().Add(-time.Hour))

	tests := map[string]string{
		"garbage":       "not-a-token",
		"wrong secret":  sign(t, jwt.SigningMethodHS256, []byte("another-secret-another-secret-xx"), jwt.RegisteredClaims{Subject: "1", ExpiresAt: future}),
		"expired":       sign(t, jwt.SigningMethodHS256, testSecret, jwt.RegisteredClaims{Subject: "1", ExpiresAt: past}),
		"no expiration": sign(t, jwt.SigningMethodHS256, testSecret, jwt.RegisteredClaims{Subject: "1"}),
		"other alg":     sign(t, jwt.SigningMethodHS512, testSecret, jwt.RegisteredClaims{Subject: "1", ExpiresAt: future}),
		"alg none":      sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, jwt.RegisteredClaims{Subject: "1", ExpiresAt: future}),
		"bad subject":   sign(t, jwt.SigningMethodHS256, testSecret, jwt.RegisteredClaims{Subject: "abc", ExpiresAt: future}),
		"zero subject":  sign(t, jwt.SigningMethodHS256, testSecret, jwt.RegisteredClaims{Subject: "0", ExpiresAt: future}),
	}
	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			id, err := ParseToken(testSecret, raw)
			assert.ErrorIs(t, err, ErrInvalidToken)
			assert.Zero(t, id)
		})
	}
}
