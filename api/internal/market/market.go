// Package market holds pure helpers for the public marketplace search: input limits, sort
// validation, and building a safe ILIKE pattern. No DB access here.
package market

import (
	"strings"
	"unicode/utf8"
)

// MaxKeywordLength is the longest search keyword accepted
const MaxKeywordLength = 100

// PageSize is how many listings a market page holds
const PageSize = 20

// MaxPage is the highest page accepted, so that the row offset cannot overflow
const MaxPage = 1_000_000

// ValidText reports whether s can be sent to the database as text: valid UTF-8 without NUL
func ValidText(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

// Sort is a validated market sort order
type Sort string

const (
	SortNewest Sort = "newest"
	SortPrice  Sort = "price"
)

// ValidateSort reports the Sort for s ("" defaults to SortNewest), or ok=false for anything else
func ValidateSort(s string) (sort Sort, ok bool) {
	switch Sort(s) {
	case "", SortNewest:
		return SortNewest, true
	case SortPrice:
		return SortPrice, true
	default:
		return "", false
	}
}

// NormalizeKeyword trims q and reports ok=false if it's over MaxKeywordLength runes
func NormalizeKeyword(q string) (keyword string, ok bool) {
	q = strings.TrimSpace(q)
	if utf8.RuneCountInString(q) > MaxKeywordLength {
		return "", false
	}
	return q, true
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// LikePattern escapes term's literal backslash, %, and _ characters -- the ones ILIKE would
// otherwise treat as wildcards -- and wraps it for a case-insensitive substring match.
// The result is always passed as a query parameter, never concatenated into SQL text.
func LikePattern(term string) string {
	return "%" + likeEscaper.Replace(term) + "%"
}
