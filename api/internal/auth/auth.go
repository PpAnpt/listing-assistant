// Package auth implements password hashing, session tokens, and account input validation.
package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// Password and name length limits
const (
	MinPasswordLength    = 8
	MaxPasswordLength    = 72 // bcrypt only uses the first 72 bytes of the password
	MaxDisplayNameLength = 80
	MaxEmailLength       = 254
)

// Roles
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// User is an account, as returned to API handlers (never carries the password hash)
type User struct {
	ID          string
	Email       string
	DisplayName string
	Role        string
}

// HashPassword hashes a plaintext password for storage
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("auth: hash password: %w", err)
	}
	return string(hash), nil
}

// VerifyPassword reports whether password matches the stored hash
func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// GenerateSessionToken returns a random, URL-safe session token
func GenerateSessionToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("auth: generate token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

// NormalizeEmail trims and lowercases an email address for storage and lookup
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateEmail reports whether email (already normalized) looks like a usable address
func ValidateEmail(email string) bool {
	if email == "" || utf8.RuneCountInString(email) > MaxEmailLength {
		return false
	}
	_, err := mail.ParseAddress(email)
	return err == nil
}

// ValidatePassword reports whether password is an acceptable length
func ValidatePassword(password string) bool {
	n := utf8.RuneCountInString(password)
	return n >= MinPasswordLength && n <= MaxPasswordLength
}

// ValidateDisplayName reports whether displayName is non-empty and reasonably short, after trimming
func ValidateDisplayName(displayName string) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(displayName))
	return n >= 1 && n <= MaxDisplayNameLength
}
