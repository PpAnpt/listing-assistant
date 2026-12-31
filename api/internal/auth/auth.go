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
	MinPasswordLength    = 8  // characters (runes)
	MaxPasswordBytes     = 72 // bcrypt rejects any password over 72 bytes once UTF-8 encoded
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

// ValidateEmail reports whether email (already normalized) is a bare address, with no display
// name or angle brackets. mail.ParseAddress alone would accept "Name <a@b.com>", so the parsed
// address is checked back against the original input.
func ValidateEmail(email string) bool {
	if email == "" || utf8.RuneCountInString(email) > MaxEmailLength {
		return false
	}
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	return addr.Address == email
}

// ValidatePassword reports whether password meets the minimum character count and fits within
// bcrypt's 72-byte limit. The minimum is counted in runes (so it means the same thing to a user
// typing in any language); the maximum must be counted in bytes, because bcrypt truncates -- and
// GenerateFromPassword errors out -- based on the UTF-8 byte length, not the character count. A
// password with multi-byte characters (e.g. Thai) can be under 72 runes but over 72 bytes.
func ValidatePassword(password string) bool {
	if utf8.RuneCountInString(password) < MinPasswordLength {
		return false
	}
	return len(password) <= MaxPasswordBytes
}

// ValidateDisplayName reports whether displayName is non-empty and reasonably short, after trimming
func ValidateDisplayName(displayName string) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(displayName))
	return n >= 1 && n <= MaxDisplayNameLength
}
