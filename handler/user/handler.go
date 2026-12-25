package user

import "gorm.io/gorm"

// Handler serves the endpoints of the logged in user.
type Handler struct {
	db *gorm.DB
}

// New creates the user Handler.
func New(db *gorm.DB) *Handler {
	return &Handler{db: db}
}
