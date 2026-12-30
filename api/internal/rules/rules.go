// Package rules holds the backend rules from the "Backend rules" section of docs/api.md.
// Apply is a pure function: it takes the raw category+claims from ai.Analyzer and returns the category+claims after the rules are applied.
package rules

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"listing-assistant/api/internal/ai"
)

const (
	SourceVisible  = "visible"
	SourceInferred = "inferred"
	SourceUnknown  = "unknown"
)

// Claim is a claim after the rules are applied; it has no id/finalValue/reviewStatus yet (that's the listing/endpoint layer's job)
type Claim struct {
	Field    string
	Value    *string
	Source   string
	Evidence *string
}

// The only fields the AI is allowed to answer (per docs/learning-B.md: every other field is always forced to unknown, so the AI never answers them)
var allowedAIFields = map[string]bool{
	"item_type": true,
	"brand":     true,
	"model":     true,
	"color":     true,
	"material":  true,
	"defect":    true,
	"accessory": true,
}

// Fields that are not deduplicated because a listing can have more than one
var dedupExempt = map[string]bool{
	"defect":    true,
	"accessory": true,
}

var knownCategories = map[string]bool{
	"phone":    true,
	"camera":   true,
	"computer": true,
	"clothing": true,
	"book":     true,
	"other":    true,
}

// Fields that must always be unknown per category (the table at the end of the "Backend rules" section of docs/api.md)
var forcedUnknownByCategory = map[string][]string{
	"phone":    {"working_condition", "battery_health", "storage_capacity", "authenticity", "age", "repair_history"},
	"computer": {"working_condition", "battery_health", "storage_capacity", "authenticity", "age", "repair_history"},
	"camera":   {"working_condition", "battery_health", "authenticity", "age", "repair_history"},
	"clothing": {"size", "authenticity", "age"},
	"book":     {"completeness"},
	"other":    {"working_condition", "age", "authenticity"},
}

// Phrases that discard the whole value when found (case-insensitive)
var forbiddenPhrases = []string{
	"fully working",
	"works properly",
	"authentic",
	"genuine",
	"never repaired",
	"no defects",
	"like new",
	"100%",
}

// Apply runs every backend rule from docs/api.md: normalize the category, filter the AI's raw claims,
// deduplicate, force an item_type claim, then add the forced-unknown fields for the category
func Apply(category string, aiClaims []ai.Claim) (string, []Claim) {
	if !knownCategories[category] {
		category = "other"
	}

	kept := make([]Claim, 0, len(aiClaims))
	for _, c := range aiClaims {
		if !allowedAIFields[c.Field] {
			continue
		}
		if c.Source != SourceVisible && c.Source != SourceInferred {
			continue
		}
		value := strings.TrimSpace(c.Value)
		if value == "" {
			continue
		}
		if containsForbiddenPhrase(value) {
			continue
		}

		evidence := normalizeEvidence(c.Evidence)
		source := c.Source
		if source == SourceVisible && evidence == nil {
			source = SourceInferred
		}

		value = capitalizeLowercase(value)

		kept = append(kept, Claim{Field: c.Field, Value: &value, Source: source, Evidence: evidence})
	}

	result := dedupClaims(kept)

	if !hasField(result, "item_type") {
		result = append([]Claim{unknownClaim("item_type")}, result...)
	}

	for _, field := range forcedUnknownByCategory[category] {
		if !hasField(result, field) {
			result = append(result, unknownClaim(field))
		}
	}

	return category, result
}

// capitalizeLowercase upper-cases the first letter of an all-lowercase value. A value that already
// has a capital, such as "iPhone", is returned unchanged.
func capitalizeLowercase(value string) string {
	if value != strings.ToLower(value) {
		return value
	}
	first, size := utf8.DecodeRuneInString(value)
	return string(unicode.ToUpper(first)) + value[size:]
}

// normalizeEvidence returns nil if evidence is empty or whitespace-only, otherwise returns it unchanged (not trimmed)
func normalizeEvidence(evidence *string) *string {
	if evidence == nil || strings.TrimSpace(*evidence) == "" {
		return nil
	}
	return evidence
}

func containsForbiddenPhrase(value string) bool {
	lower := strings.ToLower(value)
	for _, phrase := range forbiddenPhrases {
		if strings.Contains(lower, phrase) {
			return true
		}
	}
	return false
}

func dedupClaims(claims []Claim) []Claim {
	seen := make(map[string]bool, len(claims))
	out := make([]Claim, 0, len(claims))
	for _, c := range claims {
		if dedupExempt[c.Field] {
			out = append(out, c)
			continue
		}
		if seen[c.Field] {
			continue
		}
		seen[c.Field] = true
		out = append(out, c)
	}
	return out
}

func hasField(claims []Claim, field string) bool {
	for _, c := range claims {
		if c.Field == field {
			return true
		}
	}
	return false
}

func unknownClaim(field string) Claim {
	return Claim{Field: field, Value: nil, Source: SourceUnknown, Evidence: nil}
}
