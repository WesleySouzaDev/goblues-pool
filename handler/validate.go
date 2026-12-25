package handler

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

const (
	minPasswordLength = 8
	maxPasswordBytes  = 72 // bcrypt limit
)

// NormalizeEmail trims spaces and lowercases the address.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateEmail checks that email is a bare, well formed address.
func ValidateEmail(email string) error {
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || addr.Name != "" {
		return fmt.Errorf("param: email (type: string) must be a valid email address.")
	}
	return nil
}

// ValidatePassword enforces length (8 chars to 72 bytes) and character classes.
func ValidatePassword(password string) error {
	if len(password) > maxPasswordBytes {
		return fmt.Errorf("param: password (type: string) must have at most %d bytes.", maxPasswordBytes)
	}

	var length int
	var upper, lower, digit, symbol bool
	for _, r := range password {
		length++
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsDigit(r):
			digit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			symbol = true
		}
	}

	if length < minPasswordLength || !upper || !lower || !digit || !symbol {
		return errors.New("param: password (type: string) must have at least 8 characters, including uppercase, lowercase, number and symbol.")
	}
	return nil
}

// HashPassword hashes password with bcrypt.DefaultCost.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword reports whether password matches hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
