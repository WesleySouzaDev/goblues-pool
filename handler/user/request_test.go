package user

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func ptr(s string) *string { return &s }

func TestNew(t *testing.T) {
	assert.NotNil(t, New(nil))
}

func TestUpdateRequest_Normalize(t *testing.T) {
	r := UpdateRequest{Name: ptr("  Ana "), Email: ptr(" ANA@X.com ")}
	r.Normalize()
	assert.Equal(t, "Ana", *r.Name)
	assert.Equal(t, "ana@x.com", *r.Email)

	empty := UpdateRequest{}
	empty.Normalize()
	assert.Nil(t, empty.Name)
	assert.Nil(t, empty.Email)
}

func TestUpdateRequest_Validate(t *testing.T) {
	tests := map[string]struct {
		req     UpdateRequest
		wantErr string
	}{
		"only name":               {UpdateRequest{Name: ptr("Ana")}, ""},
		"only email":              {UpdateRequest{Email: ptr("a@b.com")}, ""},
		"password with current":   {UpdateRequest{CurrentPassword: ptr("old"), NewPassword: ptr("N3w!pass")}, ""},
		"nothing":                 {UpdateRequest{}, "at least one field"},
		"only current password":   {UpdateRequest{CurrentPassword: ptr("old")}, "at least one field"},
		"empty name":              {UpdateRequest{Name: ptr("")}, "param: name (type: string) is required."},
		"empty email":             {UpdateRequest{Email: ptr("")}, "param: email (type: string) is required."},
		"invalid email":           {UpdateRequest{Email: ptr("nope")}, "valid email"},
		"password without old":    {UpdateRequest{NewPassword: ptr("N3w!pass")}, "currentPassword"},
		"password with empty old": {UpdateRequest{CurrentPassword: ptr(""), NewPassword: ptr("N3w!pass")}, "currentPassword"},
		"weak new password":       {UpdateRequest{CurrentPassword: ptr("old"), NewPassword: ptr("weak")}, "at least 8"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.req.Validate()
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tt.wantErr)
			}
		})
	}
}
