package user

import (
	"errors"
	"strings"

	"goblues-pool/handler"
)

// UpdateRequest is the body of PUT /users/me. Nil fields are left unchanged.
type UpdateRequest struct {
	Name            *string `json:"name"`
	Email           *string `json:"email"`
	CurrentPassword *string `json:"currentPassword"`
	NewPassword     *string `json:"newPassword"`
}

// Normalize trims the name and normalizes the email, when sent.
func (r *UpdateRequest) Normalize() {
	if r.Name != nil {
		name := strings.TrimSpace(*r.Name)
		r.Name = &name
	}
	if r.Email != nil {
		email := handler.NormalizeEmail(*r.Email)
		r.Email = &email
	}
}

// Validate checks the sent fields. Changing the password requires the current one.
func (r *UpdateRequest) Validate() error {
	if r.Name == nil && r.Email == nil && r.NewPassword == nil {
		return errors.New("at least one field must be provided: name, email or newPassword")
	}
	if r.Name != nil && *r.Name == "" {
		return handler.ErrParamIsRequired("name", "string")
	}
	if r.Email != nil {
		if *r.Email == "" {
			return handler.ErrParamIsRequired("email", "string")
		}
		if err := handler.ValidateEmail(*r.Email); err != nil {
			return err
		}
	}
	if r.NewPassword != nil {
		if r.CurrentPassword == nil || *r.CurrentPassword == "" {
			return handler.ErrParamIsRequired("currentPassword", "string")
		}
		if err := handler.ValidatePassword(*r.NewPassword); err != nil {
			return err
		}
	}
	return nil
}
