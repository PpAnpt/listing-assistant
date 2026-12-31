package store

import (
	"context"
	"errors"
	"os"
	"testing"

	"listing-assistant/api/internal/listing"
)

// This test needs a real database. Point TEST_DATABASE_URL at a throwaway one.
func TestHideAndShowNeedAPublishedListing(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	s, err := New(ctx, url)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(s.Close)
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	user, err := s.CreateUser(ctx, "hide-show-test@example.com", "not-a-real-hash", "Test", "user")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	var id string
	t.Cleanup(func() {
		_, _ = s.Pool.Exec(ctx, `DELETE FROM listings WHERE owner_id = $1`, user.ID)
		_, _ = s.Pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, user.ID)
	})
	if err := s.Pool.QueryRow(ctx,
		`INSERT INTO listings (status, ai_category, ai_mode, owner_id, confirmed_at)
		 VALUES ($1, 'phone', 'mock', $2, now()) RETURNING id`,
		listing.StatusConfirmed, user.ID,
	).Scan(&id); err != nil {
		t.Fatalf("insert listing: %v", err)
	}

	set := func(status string) error {
		_, err := s.SetListingMarketStatus(ctx, id, user.ID, status)
		return err
	}
	wantRejected := func(step string) {
		t.Helper()
		for _, status := range []string{listing.MarketHidden, listing.MarketPublished} {
			if err := set(status); !errors.Is(err, ErrNotPublished) {
				t.Errorf("%s: set %q: err = %v, want ErrNotPublished", step, status, err)
			}
		}
		l, err := s.GetListing(ctx, id)
		if err != nil {
			t.Fatalf("GetListing: %v", err)
		}
		if l.MarketStatus != listing.MarketUnpublished {
			t.Errorf("%s: market status = %q, want unpublished", step, l.MarketStatus)
		}
	}

	wantRejected("never published")
	if _, err := s.SetListingPrice(ctx, id, user.ID, 500); err != nil {
		t.Fatalf("SetListingPrice: %v", err)
	}
	wantRejected("priced but never published")

	if _, err := s.PublishListing(ctx, id, user.ID, 500); err != nil {
		t.Fatalf("PublishListing: %v", err)
	}
	if err := set(listing.MarketHidden); err != nil {
		t.Errorf("hide after publish: %v", err)
	}
	if err := set(listing.MarketPublished); err != nil {
		t.Errorf("show after hide: %v", err)
	}
}
