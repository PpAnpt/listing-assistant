// Package listing มีโครงสร้างข้อมูล Listing/Claim ของ API ตาม docs/api.md
package listing

// สถานะของ Listing
const (
	StatusReviewing = "reviewing"
	StatusConfirmed = "confirmed"
)

// reviewStatus ของ claim ตอนสร้างร่างใหม่
const (
	ReviewPending = "pending"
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
