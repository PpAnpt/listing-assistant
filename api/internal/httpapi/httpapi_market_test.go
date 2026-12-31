package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"listing-assistant/api/internal/listing"
	"listing-assistant/api/internal/market"
)

func TestHandleListMarket(t *testing.T) {
	t.Run("success passes query params through and wraps the response", func(t *testing.T) {
		var gotKeyword, gotCategory string
		var gotSort market.Sort
		var gotPage int
		st := &fakeStore{listMarketListingsFn: func(ctx context.Context, keyword, category string, sortOrder market.Sort, page int) ([]listing.Listing, int, error) {
			gotKeyword, gotCategory, gotSort, gotPage = keyword, category, sortOrder, page
			return []listing.Listing{{ID: validUUID}}, 1, nil
		}}
		s := NewServer(st, &fakeAnalyzer{}, "mock", "")

		req := httptest.NewRequest(http.MethodGet, "/api/market?q=phone&category=phone&sort=price&page=2", nil)
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
		}
		if gotKeyword != "phone" || gotCategory != "phone" || gotSort != market.SortPrice || gotPage != 2 {
			t.Errorf("got keyword=%q category=%q sort=%q page=%d", gotKeyword, gotCategory, gotSort, gotPage)
		}
		var got marketListResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if got.TotalCount != 1 || len(got.Listings) != 1 || got.Page != 2 || got.PageSize != market.PageSize {
			t.Errorf("got = %+v", got)
		}
	})

	t.Run("defaults with no query params", func(t *testing.T) {
		var gotPage int
		var gotSort market.Sort
		st := &fakeStore{listMarketListingsFn: func(ctx context.Context, keyword, category string, sortOrder market.Sort, page int) ([]listing.Listing, int, error) {
			gotPage, gotSort = page, sortOrder
			return nil, 0, nil
		}}
		s := NewServer(st, &fakeAnalyzer{}, "mock", "")

		req := httptest.NewRequest(http.MethodGet, "/api/market", nil)
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if gotPage != 1 || gotSort != market.SortNewest {
			t.Errorf("got page=%d sort=%q", gotPage, gotSort)
		}
	})

	t.Run("keyword over 100 characters is rejected", func(t *testing.T) {
		s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")
		req := httptest.NewRequest(http.MethodGet, "/api/market?q="+strings.Repeat("a", 101), nil)
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("invalid sort is rejected", func(t *testing.T) {
		s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")
		req := httptest.NewRequest(http.MethodGet, "/api/market?sort=cheapest", nil)
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("invalid page is rejected", func(t *testing.T) {
		s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")
		req := httptest.NewRequest(http.MethodGet, "/api/market?page=0", nil)
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})
}
