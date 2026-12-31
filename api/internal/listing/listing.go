// Package listing holds the API's Listing/Claim data structures and the confirm logic (pure, no DB access)
// per docs/api.md
package listing

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Listing statuses
const (
	StatusReviewing = "reviewing"
	StatusConfirmed = "confirmed"
)

// Claim review statuses
const (
	ReviewPending  = "pending"
	ReviewAccepted = "accepted"
	ReviewEdited   = "edited"
	ReviewRejected = "rejected"
	ReviewProvided = "provided"
	ReviewSkipped  = "skipped"
)

// Actions used when confirming a listing
const (
	ActionAccept  = "accept"
	ActionEdit    = "edit"
	ActionReject  = "reject"
	ActionSkip    = "skip"
	ActionProvide = "provide"
)

// Market statuses for an owned, confirmed listing. An anonymous (ownerless) listing stays
// MarketUnpublished forever; it is never eligible to be sold through the marketplace.
const (
	MarketUnpublished = "unpublished"
	MarketPublished   = "published"
	MarketHidden      = "hidden"
)

// Price bounds, in Thai baht
const (
	MinPriceBaht = 1
	MaxPriceBaht = 10_000_000
)

// ValidatePriceBaht reports whether price is within the allowed range
func ValidatePriceBaht(price int) bool {
	return price >= MinPriceBaht && price <= MaxPriceBaht
}

// CanHide reports whether a listing in this market status may be hidden. A listing that was
// never published has nothing to hide.
func CanHide(marketStatus string) bool {
	return marketStatus != MarketUnpublished
}

// CanShow reports whether a listing may be put (back) on the marketplace. It must have been
// published before and have a price: only publish may take a listing out of unpublished.
func CanShow(marketStatus string, priceBaht *int) bool {
	return marketStatus != MarketUnpublished && priceBaht != nil
}

// Listing matches the "Data" section of docs/api.md
type Listing struct {
	ID          string  `json:"id"`
	Status      string  `json:"status"`
	Category    string  `json:"category"`
	AIMode      string  `json:"aiMode"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Claims      []Claim `json:"claims"`

	// OwnerID is never sent to clients; IsOwner (computed per-request, against the caller) is
	// how a client learns whether it may manage this listing.
	OwnerID *string `json:"-"`

	IsOwner      bool   `json:"isOwner"`
	HasPhoto     bool   `json:"hasPhoto"`
	PriceBaht    *int   `json:"priceBaht"`
	MarketStatus string `json:"marketStatus"`
}

// Claim matches the "Data" section of docs/api.md
type Claim struct {
	ID           string  `json:"id"`
	Field        string  `json:"field"`
	Value        *string `json:"value"`
	Source       string  `json:"source"`
	Evidence     *string `json:"evidence"`
	FinalValue   *string `json:"finalValue"`
	ReviewStatus string  `json:"reviewStatus"`
}

// ConfirmAction is one entry in a confirm-listing request (docs/api.md "Confirming a listing" section)
type ConfirmAction struct {
	ID     string
	Action string
	Value  string
}

// ConfirmError is a confirm-time error that maps directly onto a docs/api.md error code
type ConfirmError struct {
	Code    string
	Message string
}

func (e *ConfirmError) Error() string { return e.Message }

func newConfirmError(code, message string) *ConfirmError {
	return &ConfirmError{Code: code, Message: message}
}

// ResolveConfirm validates and applies the action for every claim per the rules in the docs/api.md
// "Confirming a listing" section. claims must all belong to the same (not yet confirmed) listing, ordered by position.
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

// trimmedValue trims leading/trailing whitespace, then checks the length is 1-200 characters (counted as runes)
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

// isConfirmedValue reports whether this claim is used when assembling the title/description
func isConfirmedValue(c Claim) bool {
	switch c.ReviewStatus {
	case ReviewAccepted, ReviewEdited, ReviewProvided:
		return c.FinalValue != nil
	}
	return false
}

var titleFields = []string{"item_type", "brand", "model", "color"}

// BuildTitle assembles the title from the accepted/edited/provided item_type, brand, model, color, space-separated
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

// fieldLabels per the "Labels" section of docs/api.md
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

// BuildDescription assembles the description, one "Label: value" line per accepted/edited/provided claim only, in claim order (position)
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
