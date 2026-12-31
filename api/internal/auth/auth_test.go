package auth

import (
	"strings"
	"testing"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !VerifyPassword(hash, "correct horse battery staple") {
		t.Fatal("VerifyPassword: expected the correct password to match")
	}
	if VerifyPassword(hash, "wrong password") {
		t.Fatal("VerifyPassword: expected the wrong password to be rejected")
	}
}

func TestGenerateSessionTokenIsUniqueAndHex(t *testing.T) {
	a, err := GenerateSessionToken()
	if err != nil {
		t.Fatalf("GenerateSessionToken: %v", err)
	}
	b, err := GenerateSessionToken()
	if err != nil {
		t.Fatalf("GenerateSessionToken: %v", err)
	}
	if a == b {
		t.Fatal("GenerateSessionToken: expected two calls to return different tokens")
	}
	if len(a) != 64 { // 32 bytes, hex-encoded
		t.Fatalf("GenerateSessionToken: expected a 64-character token, got %d", len(a))
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Seller@Example.com  "); got != "seller@example.com" {
		t.Fatalf("NormalizeEmail: got %q", got)
	}
}

func TestValidateEmail(t *testing.T) {
	cases := map[string]bool{
		"seller@example.com": true,
		"":                   false,
		"not-an-email":       false,
		"@example.com":       false,
	}
	for email, want := range cases {
		if got := ValidateEmail(email); got != want {
			t.Errorf("ValidateEmail(%q) = %v, want %v", email, got, want)
		}
	}
}

func TestValidateEmailRejectsDisplayName(t *testing.T) {
	if ValidateEmail("Name <seller@example.com>") {
		t.Fatal("expected an address with a display name to be rejected")
	}
	if !ValidateEmail("seller@example.com") {
		t.Fatal("expected a plain address to still be accepted")
	}
}

func TestValidatePassword(t *testing.T) {
	cases := map[string]bool{
		"short7":           false,
		"exactly8":         true,
		stringOfLength(72): true,
		stringOfLength(73): false,
	}
	for password, want := range cases {
		if got := ValidatePassword(password); got != want {
			t.Errorf("ValidatePassword(%q, len=%d) = %v, want %v", password, len(password), got, want)
		}
	}
}

// TestValidatePasswordMultiByte checks the rune-vs-byte distinction directly: "ก" is one rune but
// 3 bytes in UTF-8, so rune count and byte count diverge well before either limit is reached.
func TestValidatePasswordMultiByte(t *testing.T) {
	thai := func(runes int) string { return strings.Repeat("ก", runes) }

	cases := map[string]bool{
		thai(7):  false, // 7 runes (21 bytes): under the 8-character minimum
		thai(8):  true,  // 8 runes (24 bytes): meets the minimum, well under the byte limit
		thai(24): true,  // 24 runes, exactly 72 bytes: at the byte limit
		thai(25): false, // 25 runes, 75 bytes: over the byte limit, despite being well under 72 runes
	}
	for password, want := range cases {
		if got := ValidatePassword(password); got != want {
			t.Errorf("ValidatePassword(%d Thai runes, %d bytes) = %v, want %v",
				len([]rune(password)), len(password), got, want)
		}
	}
}

func TestValidateDisplayName(t *testing.T) {
	if !ValidateDisplayName("  Nok  ") {
		t.Fatal("expected a trimmed, non-empty name to be valid")
	}
	if ValidateDisplayName("   ") {
		t.Fatal("expected an all-whitespace name to be invalid")
	}
	if ValidateDisplayName(stringOfLength(81)) {
		t.Fatal("expected a name over 80 characters to be invalid")
	}
}

func stringOfLength(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}
