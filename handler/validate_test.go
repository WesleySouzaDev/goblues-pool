package handler

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeEmail(t *testing.T) {
	assert.Equal(t, "ana@goblues.com", NormalizeEmail("  Ana@GoBlues.COM \t"))
}

func TestValidateEmail(t *testing.T) {
	for _, ok := range []string{"a@b.com", "ana.silva+pool@goblues.com.br"} {
		assert.NoError(t, ValidateEmail(ok), ok)
	}
	for _, bad := range []string{"", "ana", "ana@", "@b.com", "Ana <a@b.com>", "a@b.com x"} {
		assert.Error(t, ValidateEmail(bad), bad)
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		password string
		valid    bool
	}{
		{"Str0ng!pw", true},
		{"Sen#a1çÃo", true},
		{"Sh0rt!", false},
		{"nouppercase1!", false},
		{"NOLOWERCASE1!", false},
		{"NoDigits!!", false},
		{"NoSymbol123", false},
		{"Aa1!" + strings.Repeat("x", 68), true},  // exactly 72 bytes
		{"Aa1!" + strings.Repeat("x", 69), false}, // 73 bytes
		{"Aa1!" + strings.Repeat("ç", 35), false}, // 74 bytes, only 39 chars
	}
	for _, tt := range tests {
		err := ValidatePassword(tt.password)
		if tt.valid {
			assert.NoError(t, err, tt.password)
		} else {
			assert.Error(t, err, tt.password)
		}
	}
}

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("Str0ng!pw")
	require.NoError(t, err)

	assert.NotEqual(t, "Str0ng!pw", hash)
	assert.True(t, CheckPassword(hash, "Str0ng!pw"))
	assert.False(t, CheckPassword(hash, "Wr0ng!pw"))
	assert.False(t, CheckPassword("not-a-hash", "Str0ng!pw"))
}

func TestHashPassword_TooLong(t *testing.T) {
	_, err := HashPassword(strings.Repeat("a", 73))
	assert.Error(t, err)
}
