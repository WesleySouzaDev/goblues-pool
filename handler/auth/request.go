package auth

import (
	"strings"

	"goblues-pool/handler"
)

// RegisterRequest is the body of POST /auth/register.
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Normalize trims the name and normalizes the email.
func (r *RegisterRequest) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = handler.NormalizeEmail(r.Email)
}

// Validate checks each required field and the password rules.
func (r *RegisterRequest) Validate() error {
	if r.Name == "" {
		return handler.ErrParamIsRequired("name", "string")
	}
	if r.Email == "" {
		return handler.ErrParamIsRequired("email", "string")
	}
	if r.Password == "" {
		return handler.ErrParamIsRequired("password", "string")
	}
	if err := handler.ValidateEmail(r.Email); err != nil {
		return err
	}
	return handler.ValidatePassword(r.Password)
}

// LoginRequest is the body of POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Validate checks each required field.
func (r *LoginRequest) Validate() error {
	if r.Email == "" {
		return handler.ErrParamIsRequired("email", "string")
	}
	if r.Password == "" {
		return handler.ErrParamIsRequired("password", "string")
	}
	return nil
}
