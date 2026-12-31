package listing

import "testing"

func TestCanHideAndShow(t *testing.T) {
	price := 500
	cases := []struct {
		status             string
		price              *int
		wantHide, wantShow bool
	}{
		{MarketUnpublished, nil, false, false},
		{MarketUnpublished, &price, false, false}, // price set with PATCH, never published
		{MarketPublished, &price, true, true},
		{MarketHidden, &price, true, true},
		{MarketPublished, nil, true, false}, // bad row from before the fix: can still be hidden
		{MarketHidden, nil, true, false},
	}
	for _, c := range cases {
		if got := CanHide(c.status); got != c.wantHide {
			t.Errorf("CanHide(%q) = %v, want %v", c.status, got, c.wantHide)
		}
		if got := CanShow(c.status, c.price); got != c.wantShow {
			t.Errorf("CanShow(%q, price set: %v) = %v, want %v", c.status, c.price != nil, got, c.wantShow)
		}
	}
}
