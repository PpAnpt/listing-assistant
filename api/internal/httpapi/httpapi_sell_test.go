package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"listing-assistant/api/internal/ai"
	"listing-assistant/api/internal/auth"
	"listing-assistant/api/internal/listing"
	"listing-assistant/api/internal/store"
)

func realJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.NRGBA{R: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("jpeg.Encode: %v", err)
	}
	return buf.Bytes()
}

func withSession(req *http.Request, token string) *http.Request {
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
	return req
}

// ---- POST /api/drafts, logged in ----

func TestHandleCreateDraft_LoggedInOwnsListingAndStoresPhoto(t *testing.T) {
	analyzer := &fakeAnalyzer{result: &ai.DraftResult{Category: "phone"}}
	var gotIn store.NewListing
	st := &fakeStore{
		getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
			return &auth.User{ID: "user-1"}, nil
		},
		createFn: func(ctx context.Context, in store.NewListing) (*listing.Listing, error) {
			gotIn = in
			return &listing.Listing{ID: validUUID, Status: "reviewing", IsOwner: true}, nil
		},
	}
	s := NewServer(st, analyzer, "mock", "")

	body, contentType := multipartImageBody(t, "image", string(realJPEG(t)))
	req := withSession(httptest.NewRequest(http.MethodPost, "/api/drafts", body), "tok123")
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body=%s", rec.Code, rec.Body.String())
	}
	if gotIn.OwnerID == nil || *gotIn.OwnerID != "user-1" {
		t.Errorf("OwnerID = %v, want user-1", gotIn.OwnerID)
	}
	if gotIn.PhotoData == nil {
		t.Error("expected the processed photo to be passed to the store")
	}
}

func TestHandleCreateDraft_AnonymousStillWorksWithoutStoringPhoto(t *testing.T) {
	analyzer := &fakeAnalyzer{result: &ai.DraftResult{Category: "phone"}}
	var gotIn store.NewListing
	st := &fakeStore{
		createFn: func(ctx context.Context, in store.NewListing) (*listing.Listing, error) {
			gotIn = in
			return &listing.Listing{ID: validUUID, Status: "reviewing"}, nil
		},
	}
	s := NewServer(st, analyzer, "mock", "")

	// No session cookie, and the fake jpeg signature is not a real decodable image -- which is
	// fine, because the anonymous path never touches photo.Process.
	body, contentType := multipartImageBody(t, "image", jpegSignature)
	req := httptest.NewRequest(http.MethodPost, "/api/drafts", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body=%s", rec.Code, rec.Body.String())
	}
	if gotIn.OwnerID != nil || gotIn.PhotoData != nil {
		t.Errorf("expected no owner and no stored photo, got OwnerID=%v PhotoData=%v", gotIn.OwnerID, gotIn.PhotoData != nil)
	}
}

// ---- GET /api/listings/{id}, ownership ----

func ownedListing(ownerID string) *listing.Listing {
	id := ownerID
	return &listing.Listing{ID: validUUID, Status: "confirmed", OwnerID: &id, MarketStatus: listing.MarketUnpublished}
}

func publishedListing(ownerID string) *listing.Listing {
	id := ownerID
	return &listing.Listing{ID: validUUID, Status: "confirmed", OwnerID: &id, MarketStatus: listing.MarketPublished}
}

func TestHandleGetListing_OwnerOnly(t *testing.T) {
	t.Run("anonymous caller gets not_found", func(t *testing.T) {
		st := &fakeStore{getFn: func(ctx context.Context, id string) (*listing.Listing, error) {
			return ownedListing("user-1"), nil
		}}
		s := NewServer(st, &fakeAnalyzer{}, "mock", "")

		req := httptest.NewRequest(http.MethodGet, "/api/listings/"+validUUID, nil)
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404, body=%s", rec.Code, rec.Body.String())
		}
	})

	t.Run("a different logged-in user gets not_found", func(t *testing.T) {
		st := &fakeStore{
			getFn: func(ctx context.Context, id string) (*listing.Listing, error) {
				return ownedListing("user-1"), nil
			},
			getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
				return &auth.User{ID: "user-2"}, nil
			},
		}
		s := NewServer(st, &fakeAnalyzer{}, "mock", "")

		req := withSession(httptest.NewRequest(http.MethodGet, "/api/listings/"+validUUID, nil), "tok")
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404, body=%s", rec.Code, rec.Body.String())
		}
		if got := decodeError(t, rec).Error.Code; got != "not_found" {
			t.Errorf("code = %q, want not_found", got)
		}
	})

	t.Run("the owner can read it", func(t *testing.T) {
		st := &fakeStore{
			getFn: func(ctx context.Context, id string) (*listing.Listing, error) {
				return ownedListing("user-1"), nil
			},
			getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
				return &auth.User{ID: "user-1"}, nil
			},
		}
		s := NewServer(st, &fakeAnalyzer{}, "mock", "")

		req := withSession(httptest.NewRequest(http.MethodGet, "/api/listings/"+validUUID, nil), "tok")
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
		}
		var got listing.Listing
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if !got.IsOwner {
			t.Error("expected isOwner=true for the owner")
		}
	})

	t.Run("a published listing is visible to a stranger and to anonymous", func(t *testing.T) {
		for _, withCookie := range []bool{false, true} {
			st := &fakeStore{
				getFn: func(ctx context.Context, id string) (*listing.Listing, error) {
					return publishedListing("user-1"), nil
				},
				getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
					return &auth.User{ID: "user-2"}, nil
				},
			}
			s := NewServer(st, &fakeAnalyzer{}, "mock", "")

			req := httptest.NewRequest(http.MethodGet, "/api/listings/"+validUUID, nil)
			if withCookie {
				req = withSession(req, "tok")
			}
			rec := httptest.NewRecorder()
			s.Routes().ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("withCookie=%v: status = %d, want 200, body=%s", withCookie, rec.Code, rec.Body.String())
			}
			var got listing.Listing
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got.IsOwner {
				t.Errorf("withCookie=%v: expected isOwner=false for a non-owner", withCookie)
			}
		}
	})
}

// ---- GET /api/listings/{id}/photo, ownership ----

func TestHandleGetListingPhoto_OwnerOnly(t *testing.T) {
	ownerID := "user-1"
	newFakeStore := func(sessionUser string) *fakeStore {
		return &fakeStore{
			getListingPhotoFn: func(ctx context.Context, id string) ([]byte, string, *string, string, error) {
				return []byte("jpeg-bytes"), "image/jpeg", &ownerID, listing.MarketUnpublished, nil
			},
			getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
				return &auth.User{ID: sessionUser}, nil
			},
		}
	}

	t.Run("a different user gets not_found", func(t *testing.T) {
		s := NewServer(newFakeStore("user-2"), &fakeAnalyzer{}, "mock", "")
		req := withSession(httptest.NewRequest(http.MethodGet, "/api/listings/"+validUUID+"/photo", nil), "tok")
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
	})

	t.Run("the owner gets the photo bytes", func(t *testing.T) {
		s := NewServer(newFakeStore("user-1"), &fakeAnalyzer{}, "mock", "")
		req := withSession(httptest.NewRequest(http.MethodGet, "/api/listings/"+validUUID+"/photo", nil), "tok")
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if rec.Body.String() != "jpeg-bytes" {
			t.Errorf("body = %q", rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); ct != "image/jpeg" {
			t.Errorf("Content-Type = %q", ct)
		}
	})

	t.Run("a published listing's photo is visible to anyone", func(t *testing.T) {
		st := &fakeStore{
			getListingPhotoFn: func(ctx context.Context, id string) ([]byte, string, *string, string, error) {
				return []byte("jpeg-bytes"), "image/jpeg", &ownerID, listing.MarketPublished, nil
			},
		}
		s := NewServer(st, &fakeAnalyzer{}, "mock", "")
		req := httptest.NewRequest(http.MethodGet, "/api/listings/"+validUUID+"/photo", nil)
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
		}
	})
}

// ---- POST /api/listings/{id}/publish ----

func TestHandlePublishListing(t *testing.T) {
	loggedIn := func() *fakeStore {
		return &fakeStore{getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
			return &auth.User{ID: "user-1"}, nil
		}}
	}

	t.Run("success", func(t *testing.T) {
		st := loggedIn()
		st.publishListingFn = func(ctx context.Context, id, requesterID string, priceBaht int) (*listing.Listing, error) {
			if requesterID != "user-1" || priceBaht != 500 {
				t.Errorf("unexpected args: requesterID=%q priceBaht=%d", requesterID, priceBaht)
			}
			return &listing.Listing{ID: id, MarketStatus: listing.MarketPublished}, nil
		}
		s := NewServer(st, &fakeAnalyzer{}, "mock", "")

		req := withSession(httptest.NewRequest(http.MethodPost, "/api/listings/"+validUUID+"/publish",
			strings.NewReader(`{"priceBaht":500}`)), "tok")
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
		}
	})

	t.Run("price out of range is rejected before the store is touched", func(t *testing.T) {
		st := loggedIn()
		s := NewServer(st, &fakeAnalyzer{}, "mock", "")

		req := withSession(httptest.NewRequest(http.MethodPost, "/api/listings/"+validUUID+"/publish",
			strings.NewReader(`{"priceBaht":0}`)), "tok")
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, want 422, body=%s", rec.Code, rec.Body.String())
		}
		if got := decodeError(t, rec).Error.Code; got != "invalid_price" {
			t.Errorf("code = %q, want invalid_price", got)
		}
	})

	t.Run("not logged in gets not_found", func(t *testing.T) {
		s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")
		req := httptest.NewRequest(http.MethodPost, "/api/listings/"+validUUID+"/publish", strings.NewReader(`{"priceBaht":500}`))
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
	})

	t.Run("not confirmed yet", func(t *testing.T) {
		st := loggedIn()
		st.publishListingFn = func(ctx context.Context, id, requesterID string, priceBaht int) (*listing.Listing, error) {
			return nil, store.ErrNotConfirmed
		}
		s := NewServer(st, &fakeAnalyzer{}, "mock", "")

		req := withSession(httptest.NewRequest(http.MethodPost, "/api/listings/"+validUUID+"/publish",
			strings.NewReader(`{"priceBaht":500}`)), "tok")
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, want 422, body=%s", rec.Code, rec.Body.String())
		}
		if got := decodeError(t, rec).Error.Code; got != "not_confirmed" {
			t.Errorf("code = %q, want not_confirmed", got)
		}
	})
}

// ---- PATCH /api/listings/{id}/price ----

func TestHandleSetListingPrice(t *testing.T) {
	st := &fakeStore{
		getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
			return &auth.User{ID: "user-1"}, nil
		},
		setListingPriceFn: func(ctx context.Context, id, requesterID string, priceBaht int) (*listing.Listing, error) {
			return &listing.Listing{ID: id, PriceBaht: &priceBaht}, nil
		},
	}
	s := NewServer(st, &fakeAnalyzer{}, "mock", "")

	req := withSession(httptest.NewRequest(http.MethodPatch, "/api/listings/"+validUUID+"/price",
		strings.NewReader(`{"priceBaht":999}`)), "tok")
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
	}
}

// ---- POST /api/listings/{id}/hide and /show ----

func TestHandleHideAndShowListing(t *testing.T) {
	var gotStatus string
	st := &fakeStore{
		getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
			return &auth.User{ID: "user-1"}, nil
		},
		setListingMarketStatusFn: func(ctx context.Context, id, requesterID, newStatus string) (*listing.Listing, error) {
			gotStatus = newStatus
			return &listing.Listing{ID: id, MarketStatus: newStatus}, nil
		},
	}
	s := NewServer(st, &fakeAnalyzer{}, "mock", "")

	req := withSession(httptest.NewRequest(http.MethodPost, "/api/listings/"+validUUID+"/hide", nil), "tok")
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || gotStatus != listing.MarketHidden {
		t.Fatalf("hide: status = %d, gotStatus = %q", rec.Code, gotStatus)
	}

	req = withSession(httptest.NewRequest(http.MethodPost, "/api/listings/"+validUUID+"/show", nil), "tok")
	rec = httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || gotStatus != listing.MarketPublished {
		t.Fatalf("show: status = %d, gotStatus = %q", rec.Code, gotStatus)
	}
}

// ---- GET /api/me/listings ----

func TestHandleMyListings(t *testing.T) {
	t.Run("not logged in", func(t *testing.T) {
		s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")
		req := httptest.NewRequest(http.MethodGet, "/api/me/listings", nil)
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("logged in", func(t *testing.T) {
		st := &fakeStore{
			getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
				return &auth.User{ID: "user-1"}, nil
			},
			listOwnerListingsFn: func(ctx context.Context, ownerID string) ([]listing.Listing, error) {
				if ownerID != "user-1" {
					t.Errorf("ownerID = %q", ownerID)
				}
				return []listing.Listing{{ID: validUUID, IsOwner: true}}, nil
			},
		}
		s := NewServer(st, &fakeAnalyzer{}, "mock", "")
		req := withSession(httptest.NewRequest(http.MethodGet, "/api/me/listings", nil), "tok")
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
		}
		var got myListingsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(got.Listings) != 1 {
			t.Errorf("listings = %+v", got.Listings)
		}
	})
}

func TestHandleHideAndShow_Unpublished(t *testing.T) {
	for _, action := range []string{"hide", "show"} {
		t.Run(action, func(t *testing.T) {
			st := &fakeStore{
				getSessionFn: func(ctx context.Context, token string) (*auth.User, error) {
					return &auth.User{ID: "user-1"}, nil
				},
				setListingMarketStatusFn: func(ctx context.Context, id, requesterID, newStatus string) (*listing.Listing, error) {
					return nil, store.ErrNotPublished
				},
			}
			s := NewServer(st, &fakeAnalyzer{}, "mock", "")

			req := withSession(httptest.NewRequest(http.MethodPost, "/api/listings/"+validUUID+"/"+action, nil), "tok")
			rec := httptest.NewRecorder()
			s.Routes().ServeHTTP(rec, req)

			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422, body=%s", rec.Code, rec.Body.String())
			}
			if got := decodeError(t, rec).Error.Code; got != "not_published" {
				t.Errorf("code = %q, want not_published", got)
			}
		})
	}
}
