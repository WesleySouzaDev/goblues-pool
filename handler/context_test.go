package handler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetAndGetUserID(t *testing.T) {
	ctx, _ := newTestContext()

	id, ok := GetUserID(ctx)
	assert.False(t, ok)
	assert.Zero(t, id)

	SetUserID(ctx, 9)
	id, ok = GetUserID(ctx)
	assert.True(t, ok)
	assert.Equal(t, uint(9), id)
}

func TestGetUserID_WrongTypeOrZero(t *testing.T) {
	ctx, _ := newTestContext()

	ctx.Set(UserIDKey, "9")
	_, ok := GetUserID(ctx)
	assert.False(t, ok)

	SetUserID(ctx, 0)
	_, ok = GetUserID(ctx)
	assert.False(t, ok)
}
