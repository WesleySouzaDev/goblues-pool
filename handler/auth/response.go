package auth

import "goblues-pool/schemas"

// Response is returned by register and login.
type Response struct {
	Token string               `json:"token"`
	User  schemas.UserResponse `json:"user"`
}
