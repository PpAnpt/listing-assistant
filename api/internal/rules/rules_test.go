package rules

import (
	"testing"

	"listing-assistant/api/internal/ai"
)

func strPtr(s string) *string { return &s }

func TestApply(t *testing.T) {
	tests := []struct {
		name         string
		category     string
		claims       []ai.Claim
		wantCategory string
		want         []Claim
	}{
		{
			name:         "unknown category normalizes to other",
			category:     "fridge",
			claims:       []ai.Claim{{Field: "item_type", Value: "Chair", Source: "visible", Evidence: strPtr("legs visible")}},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Chair"), Source: "visible", Evidence: strPtr("legs visible")},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "discards field outside the 7 AI fields",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "Book", Source: "visible", Evidence: strPtr("cover visible")},
				{Field: "battery_health", Value: "Good", Source: "visible", Evidence: strPtr("x")},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Book"), Source: "visible", Evidence: strPtr("cover visible")},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "discards invalid source",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "Book", Source: "user_provided", Evidence: nil},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "discards empty value",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "", Source: "visible", Evidence: nil},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "discards forbidden phrase case-insensitively",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "Phone", Source: "visible", Evidence: strPtr("x")},
				{Field: "defect", Value: "LIKE NEW condition", Source: "visible", Evidence: strPtr("x")},
				{Field: "accessory", Value: "Box is Authentic", Source: "visible", Evidence: strPtr("x")},
				{Field: "material", Value: "100% Cotton", Source: "visible", Evidence: strPtr("x")},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Phone"), Source: "visible", Evidence: strPtr("x")},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "visible without evidence downgrades to inferred",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "Phone", Source: "visible", Evidence: nil},
				{Field: "brand", Value: "Acme", Source: "visible", Evidence: strPtr("  ")},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Phone"), Source: "inferred", Evidence: nil},
				{Field: "brand", Value: strPtr("Acme"), Source: "inferred", Evidence: nil},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "value is trimmed before checking empty and before storing",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "  Phone  ", Source: "visible", Evidence: strPtr("x")},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Phone"), Source: "visible", Evidence: strPtr("x")},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "whitespace-only value is discarded like empty",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "   ", Source: "visible", Evidence: strPtr("x")},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "empty-string evidence becomes nil",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "Phone", Source: "inferred", Evidence: strPtr("")},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Phone"), Source: "inferred", Evidence: nil},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "whitespace-only evidence becomes nil and downgrades visible to inferred",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "Phone", Source: "visible", Evidence: strPtr("   ")},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Phone"), Source: "inferred", Evidence: nil},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "visible with evidence stays visible",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "Phone", Source: "visible", Evidence: strPtr("screen visible")},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Phone"), Source: "visible", Evidence: strPtr("screen visible")},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "duplicate field keeps the first",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "Phone", Source: "visible", Evidence: strPtr("x")},
				{Field: "item_type", Value: "Tablet", Source: "visible", Evidence: strPtr("x")},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Phone"), Source: "visible", Evidence: strPtr("x")},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:     "defect and accessory are exempt from dedup",
			category: "other",
			claims: []ai.Claim{
				{Field: "item_type", Value: "Phone", Source: "visible", Evidence: strPtr("x")},
				{Field: "defect", Value: "Scratch", Source: "visible", Evidence: strPtr("x")},
				{Field: "defect", Value: "Dent", Source: "visible", Evidence: strPtr("x")},
				{Field: "accessory", Value: "Charger", Source: "visible", Evidence: strPtr("x")},
				{Field: "accessory", Value: "Box", Source: "visible", Evidence: strPtr("x")},
			},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Phone"), Source: "visible", Evidence: strPtr("x")},
				{Field: "defect", Value: strPtr("Scratch"), Source: "visible", Evidence: strPtr("x")},
				{Field: "defect", Value: strPtr("Dent"), Source: "visible", Evidence: strPtr("x")},
				{Field: "accessory", Value: strPtr("Charger"), Source: "visible", Evidence: strPtr("x")},
				{Field: "accessory", Value: strPtr("Box"), Source: "visible", Evidence: strPtr("x")},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:         "missing item_type is created as unknown",
			category:     "other",
			claims:       []ai.Claim{{Field: "brand", Value: "Acme", Source: "visible", Evidence: strPtr("x")}},
			wantCategory: "other",
			want: []Claim{
				{Field: "item_type", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "brand", Value: strPtr("Acme"), Source: "visible", Evidence: strPtr("x")},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:         "forced unknown fields for phone",
			category:     "phone",
			claims:       []ai.Claim{{Field: "item_type", Value: "Phone", Source: "visible", Evidence: strPtr("x")}},
			wantCategory: "phone",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Phone"), Source: "visible", Evidence: strPtr("x")},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "battery_health", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "storage_capacity", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "repair_history", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:         "forced unknown fields for computer",
			category:     "computer",
			claims:       []ai.Claim{{Field: "item_type", Value: "Laptop", Source: "visible", Evidence: strPtr("x")}},
			wantCategory: "computer",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Laptop"), Source: "visible", Evidence: strPtr("x")},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "battery_health", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "storage_capacity", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "repair_history", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:         "forced unknown fields for camera",
			category:     "camera",
			claims:       []ai.Claim{{Field: "item_type", Value: "Camera", Source: "visible", Evidence: strPtr("x")}},
			wantCategory: "camera",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Camera"), Source: "visible", Evidence: strPtr("x")},
				{Field: "working_condition", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "battery_health", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "repair_history", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:         "forced unknown fields for clothing",
			category:     "clothing",
			claims:       []ai.Claim{{Field: "item_type", Value: "Jacket", Source: "visible", Evidence: strPtr("x")}},
			wantCategory: "clothing",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Jacket"), Source: "visible", Evidence: strPtr("x")},
				{Field: "size", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "authenticity", Value: nil, Source: "unknown", Evidence: nil},
				{Field: "age", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
		{
			name:         "forced unknown fields for book",
			category:     "book",
			claims:       []ai.Claim{{Field: "item_type", Value: "Novel", Source: "visible", Evidence: strPtr("x")}},
			wantCategory: "book",
			want: []Claim{
				{Field: "item_type", Value: strPtr("Novel"), Source: "visible", Evidence: strPtr("x")},
				{Field: "completeness", Value: nil, Source: "unknown", Evidence: nil},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotCategory, got := Apply(tt.category, tt.claims)

			if gotCategory != tt.wantCategory {
				t.Errorf("category = %q, want %q", gotCategory, tt.wantCategory)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("claims = %+v, want %+v", dump(got), dump(tt.want))
			}
			for i := range got {
				if !claimEqual(got[i], tt.want[i]) {
					t.Errorf("claim[%d] = %+v, want %+v", i, dumpOne(got[i]), dumpOne(tt.want[i]))
				}
			}
		})
	}
}

func claimEqual(a, b Claim) bool {
	if a.Field != b.Field || a.Source != b.Source {
		return false
	}
	if !strPtrEqual(a.Value, b.Value) {
		return false
	}
	return strPtrEqual(a.Evidence, b.Evidence)
}

func strPtrEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func dumpOne(c Claim) string {
	value := "nil"
	if c.Value != nil {
		value = *c.Value
	}
	evidence := "nil"
	if c.Evidence != nil {
		evidence = *c.Evidence
	}
	return c.Field + "/" + c.Source + "/value=" + value + "/evidence=" + evidence
}

func dump(claims []Claim) []string {
	out := make([]string, len(claims))
	for i, c := range claims {
		out[i] = dumpOne(c)
	}
	return out
}

func TestApply_CapitalizesLowercaseValues(t *testing.T) {
	cases := []struct{ in, want string }{
		{"handbag", "Handbag"},
		{"  black leather  ", "Black leather"},
		{"élan", "Élan"},
		{"iPhone", "iPhone"},
		{"eBay edition", "eBay edition"},
		{"Galaxy A54", "Galaxy A54"},
		{"usb-C cable", "usb-C cable"},
		{"128 gb", "128 gb"},
		{"กระเป๋า", "กระเป๋า"},
	}
	for _, c := range cases {
		_, got := Apply("other", []ai.Claim{{Field: "item_type", Value: c.in, Source: "inferred"}})
		if got[0].Value == nil || *got[0].Value != c.want {
			t.Errorf("value for %q = %+v, want %q", c.in, dumpOne(got[0]), c.want)
		}
	}
}
