package auth

import (
	"time"

	"gorm.io/gorm"
)

// Handler serves the public authentication endpoints.
type Handler struct {
	db        *gorm.DB
	secret    []byte
	expiresIn time.Duration
	now       func() time.Time
}

// New creates the auth Handler.
func New(db *gorm.DB, secret []byte, expiresIn time.Duration) *Handler {
	return &Handler{db: db, secret: secret, expiresIn: expiresIn, now: time.Now}
}
