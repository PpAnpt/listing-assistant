package market

import (
	"strings"
	"testing"
)

func TestValidateSort(t *testing.T) {
	cases := []struct {
		in     string
		want   Sort
		wantOK bool
	}{
		{"", SortNewest, true},
		{"newest", SortNewest, true},
		{"price", SortPrice, true},
		{"cheapest", "", false},
		{"PRICE", "", false}, // exact match only, no case-folding
	}
	for _, c := range cases {
		got, ok := ValidateSort(c.in)
		if got != c.want || ok != c.wantOK {
			t.Errorf("ValidateSort(%q) = (%q, %v), want (%q, %v)", c.in, got, ok, c.want, c.wantOK)
		}
	}
}

func TestNormalizeKeyword(t *testing.T) {
	if got, ok := NormalizeKeyword("  phone  "); got != "phone" || !ok {
		t.Errorf("got (%q, %v)", got, ok)
	}
	if _, ok := NormalizeKeyword(strings.Repeat("a", 101)); ok {
		t.Error("expected a 101-character keyword to be rejected")
	}
	if _, ok := NormalizeKeyword(strings.Repeat("a", 100)); !ok {
		t.Error("expected exactly 100 characters to be accepted")
	}
}

func TestLikePattern(t *testing.T) {
	cases := map[string]string{
		"phone":      `%phone%`,
		"50% off":    `%50\% off%`,
		"a_b":        `%a\_b%`,
		`back\slash`: `%back\\slash%`,
	}
	for in, want := range cases {
		if got := LikePattern(in); got != want {
			t.Errorf("LikePattern(%q) = %q, want %q", in, got, want)
		}
	}
}
