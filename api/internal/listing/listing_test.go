package listing

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
)

func strPtr(s string) *string { return &s }

// TestBuildTitleAndDescription_Fixture compares directly against docs/fixtures/draft.json + confirm.json
func TestBuildTitleAndDescription_Fixture(t *testing.T) {
	var draft struct {
		Claims []Claim `json:"claims"`
	}
	readFixture(t, "../../../docs/fixtures/draft.json", &draft)

	var confirm struct {
		Request struct {
			SecondsSpent int `json:"secondsSpent"`
			Claims       []struct {
				ID     string `json:"id"`
				Action string `json:"action"`
				Value  string `json:"value"`
			} `json:"claims"`
		} `json:"request"`
		Response struct {
			ID          string `json:"id"`
			Status      string `json:"status"`
			Title       string `json:"title"`
			Description string `json:"description"`
		} `json:"response"`
	}
	readFixture(t, "../../../docs/fixtures/confirm.json", &confirm)

	actions := make([]ConfirmAction, len(confirm.Request.Claims))
	for i, c := range confirm.Request.Claims {
		actions[i] = ConfirmAction{ID: c.ID, Action: c.Action, Value: c.Value}
	}

	resolved, err := ResolveConfirm(draft.Claims, actions)
	if err != nil {
		t.Fatalf("ResolveConfirm() error = %v", err)
	}

	if got := BuildTitle(resolved); got != confirm.Response.Title {
		t.Errorf("BuildTitle() = %q, want %q", got, confirm.Response.Title)
	}
	if got := BuildDescription(resolved); got != confirm.Response.Description {
		t.Errorf("BuildDescription() = %q, want %q", got, confirm.Response.Description)
	}
}

func readFixture(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("parse fixture %s: %v", path, err)
	}
}

func baseClaims() []Claim {
	return []Claim{
		{ID: "c1", Field: "item_type", Value: strPtr("Mobile phone"), Source: "visible", ReviewStatus: ReviewPending},
		{ID: "c2", Field: "brand", Value: strPtr("Samsung"), Source: "visible", ReviewStatus: ReviewPending},
		{ID: "c3", Field: "working_condition", Value: nil, Source: "unknown", ReviewStatus: ReviewPending},
	}
}

func TestResolveConfirm(t *testing.T) {
	t.Run("accept keeps value and source", func(t *testing.T) {
		claims := baseClaims()
		resolved, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionAccept},
			{ID: "c2", Action: ActionAccept},
			{ID: "c3", Action: ActionSkip},
		})
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		c1 := findClaim(resolved, "c1")
		if c1.FinalValue == nil || *c1.FinalValue != "Mobile phone" || c1.ReviewStatus != ReviewAccepted || c1.Source != "visible" {
			t.Errorf("c1 = %+v", c1)
		}
	})

	t.Run("edit overrides value, keeps source", func(t *testing.T) {
		claims := baseClaims()
		resolved, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionEdit, Value: "  Tablet  "},
			{ID: "c2", Action: ActionSkip},
			{ID: "c3", Action: ActionSkip},
		})
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		c1 := findClaim(resolved, "c1")
		if c1.FinalValue == nil || *c1.FinalValue != "Tablet" || c1.ReviewStatus != ReviewEdited || c1.Source != "visible" {
			t.Errorf("c1 = %+v", c1)
		}
	})

	t.Run("provide on unknown sets value and user_provided source", func(t *testing.T) {
		claims := baseClaims()
		resolved, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionAccept},
			{ID: "c2", Action: ActionSkip},
			{ID: "c3", Action: ActionProvide, Value: "Powers on"},
		})
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		c3 := findClaim(resolved, "c3")
		if c3.FinalValue == nil || *c3.FinalValue != "Powers on" || c3.ReviewStatus != ReviewProvided || c3.Source != "user_provided" {
			t.Errorf("c3 = %+v", c3)
		}
	})

	t.Run("reject and skip set finalValue nil", func(t *testing.T) {
		claims := baseClaims()
		resolved, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionAccept},
			{ID: "c2", Action: ActionReject},
			{ID: "c3", Action: ActionSkip},
		})
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		c2 := findClaim(resolved, "c2")
		if c2.FinalValue != nil || c2.ReviewStatus != ReviewRejected {
			t.Errorf("c2 = %+v", c2)
		}
		c3 := findClaim(resolved, "c3")
		if c3.FinalValue != nil || c3.ReviewStatus != ReviewSkipped {
			t.Errorf("c3 = %+v", c3)
		}
	})

	t.Run("unknown claim id is invalid_request", func(t *testing.T) {
		claims := baseClaims()
		_, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionAccept},
			{ID: "c2", Action: ActionAccept},
			{ID: "does-not-exist", Action: ActionSkip},
		})
		assertConfirmError(t, err, "invalid_request")
	})

	t.Run("duplicate claim id is invalid_request", func(t *testing.T) {
		claims := baseClaims()
		_, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionAccept},
			{ID: "c1", Action: ActionAccept},
			{ID: "c2", Action: ActionAccept},
			{ID: "c3", Action: ActionSkip},
		})
		assertConfirmError(t, err, "invalid_request")
	})

	t.Run("missing a claim is unresolved_claims", func(t *testing.T) {
		claims := baseClaims()
		_, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionAccept},
			{ID: "c2", Action: ActionAccept},
		})
		assertConfirmError(t, err, "unresolved_claims")
	})

	t.Run("accept on unknown-value claim is invalid_action", func(t *testing.T) {
		claims := baseClaims()
		_, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionAccept},
			{ID: "c2", Action: ActionAccept},
			{ID: "c3", Action: ActionAccept},
		})
		assertConfirmError(t, err, "invalid_action")
	})

	t.Run("provide on claim that already has a value is invalid_action", func(t *testing.T) {
		claims := baseClaims()
		_, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionProvide, Value: "x"},
			{ID: "c2", Action: ActionAccept},
			{ID: "c3", Action: ActionSkip},
		})
		assertConfirmError(t, err, "invalid_action")
	})

	t.Run("unknown action string is invalid_action", func(t *testing.T) {
		claims := baseClaims()
		_, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: "approve"},
			{ID: "c2", Action: ActionAccept},
			{ID: "c3", Action: ActionSkip},
		})
		assertConfirmError(t, err, "invalid_action")
	})

	t.Run("edit with empty value is invalid_value", func(t *testing.T) {
		claims := baseClaims()
		_, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionEdit, Value: "   "},
			{ID: "c2", Action: ActionAccept},
			{ID: "c3", Action: ActionSkip},
		})
		assertConfirmError(t, err, "invalid_value")
	})

	t.Run("edit with value over 200 runes is invalid_value", func(t *testing.T) {
		claims := baseClaims()
		long := make([]rune, 201)
		for i := range long {
			long[i] = 'a'
		}
		_, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionEdit, Value: string(long)},
			{ID: "c2", Action: ActionAccept},
			{ID: "c3", Action: ActionSkip},
		})
		assertConfirmError(t, err, "invalid_value")
	})

	t.Run("item_type rejected makes listing unconfirmable", func(t *testing.T) {
		claims := baseClaims()
		_, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionReject},
			{ID: "c2", Action: ActionAccept},
			{ID: "c3", Action: ActionSkip},
		})
		assertConfirmError(t, err, "missing_required")
	})

	t.Run("item_type skipped makes listing unconfirmable", func(t *testing.T) {
		claims := baseClaims()
		_, err := ResolveConfirm(claims, []ConfirmAction{
			{ID: "c1", Action: ActionSkip},
			{ID: "c2", Action: ActionAccept},
			{ID: "c3", Action: ActionSkip},
		})
		assertConfirmError(t, err, "missing_required")
	})
}

func findClaim(claims []Claim, id string) Claim {
	for _, c := range claims {
		if c.ID == id {
			return c
		}
	}
	return Claim{}
}

func assertConfirmError(t *testing.T, err error, wantCode string) {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil, want *ConfirmError with code %q", wantCode)
	}
	var confirmErr *ConfirmError
	if !errors.As(err, &confirmErr) {
		t.Fatalf("err = %v (%T), want *ConfirmError", err, err)
	}
	if confirmErr.Code != wantCode {
		t.Errorf("code = %q, want %q", confirmErr.Code, wantCode)
	}
}

func TestBuildTitle(t *testing.T) {
	claims := []Claim{
		{Field: "item_type", FinalValue: strPtr("Phone"), ReviewStatus: ReviewAccepted},
		{Field: "model", FinalValue: strPtr("A54"), ReviewStatus: ReviewEdited},
		{Field: "brand", FinalValue: nil, ReviewStatus: ReviewRejected},
	}
	if got := BuildTitle(claims); got != "Phone A54" {
		t.Errorf("BuildTitle() = %q, want %q", got, "Phone A54")
	}
}

func TestBuildDescription(t *testing.T) {
	claims := []Claim{
		{Field: "item_type", FinalValue: strPtr("Phone"), ReviewStatus: ReviewAccepted},
		{Field: "brand", FinalValue: nil, ReviewStatus: ReviewSkipped},
		{Field: "defect", FinalValue: strPtr("Scratch"), ReviewStatus: ReviewProvided},
	}
	want := "Item type: Phone\nDefect: Scratch"
	if got := BuildDescription(claims); got != want {
		t.Errorf("BuildDescription() = %q, want %q", got, want)
	}
}

// Capitalizing applies to AI values only; what the user typed is kept as is.
func TestResolveConfirm_KeepsUserTypedCase(t *testing.T) {
	claims := []Claim{
		{ID: "1", Field: "item_type", Value: strPtr("Handbag")},
		{ID: "2", Field: "age"},
	}
	got, err := ResolveConfirm(claims, []ConfirmAction{
		{ID: "1", Action: ActionEdit, Value: "tote bag"},
		{ID: "2", Action: ActionProvide, Value: "two years"},
	})
	if err != nil {
		t.Fatalf("ResolveConfirm() error = %v", err)
	}
	for i, want := range []string{"tote bag", "two years"} {
		if *got[i].FinalValue != want {
			t.Errorf("FinalValue = %q, want %q", *got[i].FinalValue, want)
		}
	}
}
