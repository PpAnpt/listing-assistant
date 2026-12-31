package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"listing-assistant/api/internal/auth"
	"listing-assistant/api/internal/listing"
)

func TestPublishedListingShowsClaimsOnlyToItsOwner(t *testing.T) {
	const owner = "user-1"
	value, evidence, final := "secret-rejected-value", "secret-evidence", "secret-final-value"
	newStore := func(ownerID *string) *fakeStore {
		return &fakeStore{
			getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
				return &auth.User{ID: token}, nil
			},
			getFn: func(ctx context.Context, id string) (*listing.Listing, error) {
				return &listing.Listing{
					ID: id, Status: listing.StatusConfirmed, Title: "Phone", OwnerID: ownerID,
					MarketStatus: listing.MarketPublished,
					Claims: []listing.Claim{
						{ID: "c1", Field: "defect", Value: &value, Evidence: &evidence, ReviewStatus: "rejected"},
						{ID: "c2", Field: "brand", FinalValue: &final, ReviewStatus: "edited"},
					},
				}, nil
			},
		}
	}
	get := func(t *testing.T, st *fakeStore, user string) (string, listing.Listing) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/listings/"+validUUID, nil)
		if user != "" {
			req = withSession(req, user)
		}
		rec := httptest.NewRecorder()
		NewServer(st, &fakeAnalyzer{}, "mock", "").Routes().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
		}
		var l listing.Listing
		if err := json.Unmarshal(rec.Body.Bytes(), &l); err != nil {
			t.Fatalf("decode: %v", err)
		}
		return rec.Body.String(), l
	}
	ownerID := owner

	for name, user := range map[string]string{"anonymous": "", "another user": "user-2"} {
		t.Run(name, func(t *testing.T) {
			body, _ := get(t, newStore(&ownerID), user)
			if !strings.Contains(body, `"claims":[]`) {
				t.Errorf("want an empty claims array, body=%s", body)
			}
			for _, secret := range []string{value, evidence, final, "rejected"} {
				if strings.Contains(body, secret) {
					t.Errorf("body contains %q: %s", secret, body)
				}
			}
		})
	}

	t.Run("owner", func(t *testing.T) {
		body, l := get(t, newStore(&ownerID), owner)
		if len(l.Claims) != 2 {
			t.Fatalf("claims = %d, want 2", len(l.Claims))
		}
		for _, want := range []string{value, evidence, final} {
			if !strings.Contains(body, want) {
				t.Errorf("owner body is missing %q", want)
			}
		}
	})

	// The logged-out flow from v1 reviews its own claims, so an ownerless listing keeps them.
	t.Run("listing without an owner", func(t *testing.T) {
		if _, l := get(t, newStore(nil), ""); len(l.Claims) != 2 {
			t.Errorf("claims = %d, want 2", len(l.Claims))
		}
	})
}

func TestHandleListMarketRejectsUnusableInput(t *testing.T) {
	for _, query := range []string{
		"page=9223372036854775807", "page=1000001", "q=%00", "q=%ff", "category=%00", "category=%ff",
	} {
		// The fake store has no market function, so reaching it would panic.
		s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/market?"+query, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", query, rec.Code)
		}
	}
}
