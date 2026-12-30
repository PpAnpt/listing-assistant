// Package rules มีกฎฝั่ง backend ตาม docs/api.md หัวข้อ "กฎฝั่ง backend"
// Apply เป็น pure function: เอา category+claims ดิบจาก ai.Analyzer เข้ามา แล้วตอบ category+claims ที่ผ่านกฎแล้ว
package rules

import (
	"strings"

	"listing-assistant/api/internal/ai"
)

const (
	SourceVisible  = "visible"
	SourceInferred = "inferred"
	SourceUnknown  = "unknown"
)

// Claim คือ claim หลังผ่านกฎ ยังไม่มี id/finalValue/reviewStatus (เป็นหน้าที่ของชั้น listing/endpoint)
type Claim struct {
	Field    string
	Value    *string
	Source   string
	Evidence *string
}

// field ที่ AI ตอบได้เท่านั้น (ตาม docs/learning-B.md: field อื่นบังคับ unknown เสมอ ไม่ให้ AI ตอบ)
var allowedAIFields = map[string]bool{
	"item_type": true,
	"brand":     true,
	"model":     true,
	"color":     true,
	"material":  true,
	"defect":    true,
	"accessory": true,
}

// field ที่ไม่ dedup เพราะมีได้หลายข้อ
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

// ช่องที่ต้องเป็น unknown เสมอตาม category (docs/api.md ตารางท้ายหัวข้อกฎฝั่ง backend)
var forcedUnknownByCategory = map[string][]string{
	"phone":    {"working_condition", "battery_health", "storage_capacity", "authenticity", "age", "repair_history"},
	"computer": {"working_condition", "battery_health", "storage_capacity", "authenticity", "age", "repair_history"},
	"camera":   {"working_condition", "battery_health", "authenticity", "age", "repair_history"},
	"clothing": {"size", "authenticity", "age"},
	"book":     {"completeness"},
	"other":    {"working_condition", "age", "authenticity"},
}

// คำที่ทิ้งค่าทิ้งทั้งข้อถ้าเจอ (ตรวจไม่สนตัวพิมพ์เล็กใหญ่)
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

// Apply ทำกฎฝั่ง backend ครบตาม docs/api.md: normalize category, กรอง claims ดิบจาก AI,
// dedup, บังคับ item_type, แล้วเติม forced-unknown ตาม category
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

// normalizeEvidence คืน nil ถ้า evidence ว่างหรือมีแต่ช่องว่าง ไม่งั้นคืนค่าเดิม (ไม่ trim)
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
