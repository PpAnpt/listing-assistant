// Package listing มีโครงสร้างข้อมูล Listing/Claim ของ API และ logic ยืนยันประกาศ (pure, ไม่แตะ DB)
// ตาม docs/api.md
package listing

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// สถานะของ Listing
const (
	StatusReviewing = "reviewing"
	StatusConfirmed = "confirmed"
)

// reviewStatus ของ claim
const (
	ReviewPending  = "pending"
	ReviewAccepted = "accepted"
	ReviewEdited   = "edited"
	ReviewRejected = "rejected"
	ReviewProvided = "provided"
	ReviewSkipped  = "skipped"
)

// action ที่ใช้ตอนยืนยันประกาศ
const (
	ActionAccept  = "accept"
	ActionEdit    = "edit"
	ActionReject  = "reject"
	ActionSkip    = "skip"
	ActionProvide = "provide"
)

// Listing ตรงกับ docs/api.md หัวข้อ "ข้อมูล"
type Listing struct {
	ID          string  `json:"id"`
	Status      string  `json:"status"`
	Category    string  `json:"category"`
	AIMode      string  `json:"aiMode"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Claims      []Claim `json:"claims"`
}

// Claim ตรงกับ docs/api.md หัวข้อ "ข้อมูล"
type Claim struct {
	ID           string  `json:"id"`
	Field        string  `json:"field"`
	Value        *string `json:"value"`
	Source       string  `json:"source"`
	Evidence     *string `json:"evidence"`
	FinalValue   *string `json:"finalValue"`
	ReviewStatus string  `json:"reviewStatus"`
}

// ConfirmAction คือ 1 รายการใน request ยืนยันประกาศ (docs/api.md หัวข้อ "ยืนยันประกาศ")
type ConfirmAction struct {
	ID     string
	Action string
	Value  string
}

// ConfirmError คือ error ตอนยืนยันประกาศที่ map เข้ารหัสใน docs/api.md ได้ตรง ๆ
type ConfirmError struct {
	Code    string
	Message string
}

func (e *ConfirmError) Error() string { return e.Message }

func newConfirmError(code, message string) *ConfirmError {
	return &ConfirmError{Code: code, Message: message}
}

// ResolveConfirm ตรวจและ apply action ของทุก claim ตามกฎใน docs/api.md หัวข้อ "ยืนยันประกาศ"
// claims ต้องเป็น claims ของ listing เดียวกันทั้งหมด (ยังไม่ confirm) เรียงตาม position
func ResolveConfirm(claims []Claim, actions []ConfirmAction) ([]Claim, error) {
	result := make([]Claim, len(claims))
	copy(result, claims)

	byID := make(map[string]*Claim, len(result))
	for i := range result {
		byID[result[i].ID] = &result[i]
	}

	seen := make(map[string]bool, len(actions))
	for _, a := range actions {
		if seen[a.ID] {
			return nil, newConfirmError("invalid_request", fmt.Sprintf("duplicate claim id %q", a.ID))
		}
		seen[a.ID] = true

		claim, ok := byID[a.ID]
		if !ok {
			return nil, newConfirmError("invalid_request", fmt.Sprintf("unknown claim id %q", a.ID))
		}

		if err := applyAction(claim, a); err != nil {
			return nil, err
		}
	}

	if len(seen) != len(result) {
		return nil, newConfirmError("unresolved_claims", "not all claims have been reviewed yet")
	}

	if !itemTypeResolved(result) {
		return nil, newConfirmError("missing_required", "item_type must be usable to confirm")
	}

	return result, nil
}

func applyAction(claim *Claim, a ConfirmAction) error {
	hasValue := claim.Value != nil

	switch a.Action {
	case ActionAccept:
		if !hasValue {
			return invalidAction(a)
		}
		v := *claim.Value
		claim.FinalValue = &v
		claim.ReviewStatus = ReviewAccepted
	case ActionEdit:
		if !hasValue {
			return invalidAction(a)
		}
		v, err := trimmedValue(a.Value)
		if err != nil {
			return err
		}
		claim.FinalValue = &v
		claim.ReviewStatus = ReviewEdited
	case ActionReject:
		if !hasValue {
			return invalidAction(a)
		}
		claim.FinalValue = nil
		claim.ReviewStatus = ReviewRejected
	case ActionProvide:
		if hasValue {
			return invalidAction(a)
		}
		v, err := trimmedValue(a.Value)
		if err != nil {
			return err
		}
		claim.FinalValue = &v
		claim.ReviewStatus = ReviewProvided
		claim.Source = "user_provided"
	case ActionSkip:
		claim.FinalValue = nil
		claim.ReviewStatus = ReviewSkipped
	default:
		return newConfirmError("invalid_action", fmt.Sprintf("unknown action %q", a.Action))
	}
	return nil
}

func invalidAction(a ConfirmAction) error {
	return newConfirmError("invalid_action", fmt.Sprintf("action %q is not valid for claim %q", a.Action, a.ID))
}

// trimmedValue ตัดช่องว่างหัวท้าย แล้วเช็กว่ายาว 1-200 ตัวอักษร (นับเป็น rune)
func trimmedValue(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(v)
	if n < 1 || n > 200 {
		return "", newConfirmError("invalid_value", "value must be 1-200 characters after trimming")
	}
	return v, nil
}

func itemTypeResolved(claims []Claim) bool {
	for _, c := range claims {
		if c.Field == "item_type" {
			return c.FinalValue != nil
		}
	}
	return false
}

// isConfirmedValue บอกว่า claim นี้ถูกนำไปใช้ประกอบ title/description ไหม
func isConfirmedValue(c Claim) bool {
	switch c.ReviewStatus {
	case ReviewAccepted, ReviewEdited, ReviewProvided:
		return c.FinalValue != nil
	}
	return false
}

var titleFields = []string{"item_type", "brand", "model", "color"}

// BuildTitle ประกอบ title จาก item_type, brand, model, color ที่ accepted/edited/provided คั่นด้วยเว้นวรรค
func BuildTitle(claims []Claim) string {
	byField := make(map[string]Claim, len(claims))
	for _, c := range claims {
		byField[c.Field] = c
	}

	parts := make([]string, 0, len(titleFields))
	for _, field := range titleFields {
		c, ok := byField[field]
		if ok && isConfirmedValue(c) {
			parts = append(parts, *c.FinalValue)
		}
	}
	return strings.Join(parts, " ")
}

// fieldLabels ตาม docs/api.md หัวข้อ "ป้าย"
var fieldLabels = map[string]string{
	"item_type":         "Item type",
	"brand":             "Brand",
	"model":             "Model",
	"color":             "Color",
	"material":          "Material",
	"defect":            "Defect",
	"accessory":         "Included accessory",
	"size":              "Size",
	"storage_capacity":  "Storage capacity",
	"battery_health":    "Battery health",
	"working_condition": "Working condition",
	"authenticity":      "Authenticity",
	"age":               "Age",
	"repair_history":    "Repair history",
	"completeness":      "Completeness",
}

// BuildDescription ประกอบ description บรรทัดละ "ป้าย: ค่า" จาก accepted/edited/provided เท่านั้น เรียงตาม position (ลำดับของ claims)
func BuildDescription(claims []Claim) string {
	lines := make([]string, 0, len(claims))
	for _, c := range claims {
		if !isConfirmedValue(c) {
			continue
		}
		lines = append(lines, fieldLabels[c.Field]+": "+*c.FinalValue)
	}
	return strings.Join(lines, "\n")
}
