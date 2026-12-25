package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	h := New(nil, []byte("s"), time.Hour)

	assert.Equal(t, []byte("s"), h.secret)
	assert.Equal(t, time.Hour, h.expiresIn)
	assert.NotNil(t, h.now)
}

func TestRegisterRequest_Normalize(t *testing.T) {
	r := RegisterRequest{Name: "  Ana  ", Email: " Ana@X.com "}
	r.Normalize()

	assert.Equal(t, "Ana", r.Name)
	assert.Equal(t, "ana@x.com", r.Email)
}

func TestRegisterRequest_Validate(t *testing.T) {
	valid := RegisterRequest{Name: "Ana", Email: "ana@x.com", Password: "Str0ng!pw"}
	assert.NoError(t, valid.Validate())

	tests := map[string]struct {
		mutate  func(*RegisterRequest)
		wantErr string
	}{
		"missing name":     {func(r *RegisterRequest) { r.Name = "" }, "param: name (type: string) is required."},
		"missing email":    {func(r *RegisterRequest) { r.Email = "" }, "param: email (type: string) is required."},
		"missing password": {func(r *RegisterRequest) { r.Password = "" }, "param: password (type: string) is required."},
		"invalid email":    {func(r *RegisterRequest) { r.Email = "nope" }, "valid email"},
		"weak password":    {func(r *RegisterRequest) { r.Password = "weak" }, "at least 8 characters"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := valid
			tt.mutate(&r)
			err := r.Validate()
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestLoginRequest_Validate(t *testing.T) {
	assert.NoError(t, (&LoginRequest{Email: "a@b.com", Password: "x"}).Validate())
	assert.EqualError(t, (&LoginRequest{Password: "x"}).Validate(), "param: email (type: string) is required.")
	assert.EqualError(t, (&LoginRequest{Email: "a@b.com"}).Validate(), "param: password (type: string) is required.")
}
