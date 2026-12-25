package schemas_test

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"goblues-pool/config"
	"goblues-pool/schemas"
)

func TestUser_ToResponse(t *testing.T) {
	now := time.Now()
	u := schemas.User{
		Model:        gorm.Model{ID: 7, CreatedAt: now, UpdatedAt: now},
		Name:         "Ana",
		Email:        "ana@goblues.com",
		PasswordHash: "secret-hash",
	}

	resp := u.ToResponse()

	assert.Equal(t, schemas.UserResponse{ID: 7, Name: "Ana", Email: "ana@goblues.com", CreatedAt: now, UpdatedAt: now}, resp)

	raw, err := json.Marshal(resp)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "secret-hash")
	assert.Contains(t, string(raw), `"createdAt"`)
}

func TestUser_EmailUniqueIgnoresSoftDeleted(t *testing.T) {
	db, err := config.OpenSQLite(filepath.Join(t.TempDir(), "test.db"))
	require.NoError(t, err)

	first := schemas.User{Name: "A", Email: "a@a.com", PasswordHash: "x"}
	require.NoError(t, db.Create(&first).Error)

	err = db.Create(&schemas.User{Name: "B", Email: "a@a.com", PasswordHash: "x"}).Error
	assert.True(t, errors.Is(err, gorm.ErrDuplicatedKey), "expected duplicated key, got %v", err)

	require.NoError(t, db.Delete(&first).Error)
	assert.NoError(t, db.Create(&schemas.User{Name: "C", Email: "a@a.com", PasswordHash: "x"}).Error)
}
