package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"listing-assistant/api/internal/ai"
	"listing-assistant/api/internal/auth"
	"listing-assistant/api/internal/listing"
	"listing-assistant/api/internal/market"
	"listing-assistant/api/internal/rules"
	"listing-assistant/api/internal/store"
)

// ---- fakes (no real DB, no real Gemini) ----

type fakeStore struct {
	pingErr error

	createFn  func(ctx context.Context, in store.NewListing) (*listing.Listing, error)
	getFn     func(ctx context.Context, id string) (*listing.Listing, error)
	confirmFn func(ctx context.Context, id string, secondsSpent int, actions []listing.ConfirmAction, requesterID *string) (string, string, error)

	getListingPhotoFn        func(ctx context.Context, id string) ([]byte, string, *string, string, error)
	publishListingFn         func(ctx context.Context, id, requesterID string, priceBaht int) (*listing.Listing, error)
	setListingPriceFn        func(ctx context.Context, id, requesterID string, priceBaht int) (*listing.Listing, error)
	setListingMarketStatusFn func(ctx context.Context, id, requesterID, newStatus string) (*listing.Listing, error)
	listOwnerListingsFn      func(ctx context.Context, ownerID string) ([]listing.Listing, error)
	listMarketListingsFn     func(ctx context.Context, keyword, category string, sortOrder market.Sort, page int) ([]listing.Listing, int, error)

	createUserFn    func(ctx context.Context, email, passwordHash, displayName, role string) (*auth.User, error)
	verifyLoginFn   func(ctx context.Context, email, password string) (*auth.User, error)
	createSessionFn func(ctx context.Context, userID string) (string, time.Time, error)
	getSessionFn    func(ctx context.Context, token string) (*auth.User, error)
	deleteSessionFn func(ctx context.Context, token string) error
}

func (f *fakeStore) Ping(ctx context.Context) error { return f.pingErr }

func (f *fakeStore) CreateListing(ctx context.Context, in store.NewListing) (*listing.Listing, error) {
	return f.createFn(ctx, in)
}

func (f *fakeStore) GetListing(ctx context.Context, id string) (*listing.Listing, error) {
	return f.getFn(ctx, id)
}

func (f *fakeStore) ConfirmListing(ctx context.Context, id string, secondsSpent int, actions []listing.ConfirmAction, requesterID *string) (string, string, error) {
	return f.confirmFn(ctx, id, secondsSpent, actions, requesterID)
}

func (f *fakeStore) GetListingPhoto(ctx context.Context, id string) ([]byte, string, *string, string, error) {
	return f.getListingPhotoFn(ctx, id)
}

func (f *fakeStore) PublishListing(ctx context.Context, id, requesterID string, priceBaht int) (*listing.Listing, error) {
	return f.publishListingFn(ctx, id, requesterID, priceBaht)
}

func (f *fakeStore) SetListingPrice(ctx context.Context, id, requesterID string, priceBaht int) (*listing.Listing, error) {
	return f.setListingPriceFn(ctx, id, requesterID, priceBaht)
}

func (f *fakeStore) SetListingMarketStatus(ctx context.Context, id, requesterID, newStatus string) (*listing.Listing, error) {
	return f.setListingMarketStatusFn(ctx, id, requesterID, newStatus)
}

func (f *fakeStore) ListOwnerListings(ctx context.Context, ownerID string) ([]listing.Listing, error) {
	return f.listOwnerListingsFn(ctx, ownerID)
}

func (f *fakeStore) ListMarketListings(ctx context.Context, keyword, category string, sortOrder market.Sort, page int) ([]listing.Listing, int, error) {
	return f.listMarketListingsFn(ctx, keyword, category, sortOrder, page)
}

func (f *fakeStore) CreateUser(ctx context.Context, email, passwordHash, displayName, role string) (*auth.User, error) {
	return f.createUserFn(ctx, email, passwordHash, displayName, role)
}

func (f *fakeStore) VerifyLogin(ctx context.Context, email, password string) (*auth.User, error) {
	return f.verifyLoginFn(ctx, email, password)
}

func (f *fakeStore) CreateSession(ctx context.Context, userID string) (string, time.Time, error) {
	return f.createSessionFn(ctx, userID)
}

func (f *fakeStore) GetSessionUser(ctx context.Context, token string) (*auth.User, error) {
	return f.getSessionFn(ctx, token)
}

func (f *fakeStore) DeleteSession(ctx context.Context, token string) error {
	return f.deleteSessionFn(ctx, token)
}

type fakeAnalyzer struct {
	result *ai.DraftResult
	err    error
}

func (f *fakeAnalyzer) Analyze(ctx context.Context, image []byte, mimeType string) (*ai.DraftResult, error) {
	return f.result, f.err
}

const validUUID = "22222222-2222-4222-8222-000000000001"

const jpegSignature = "\xFF\xD8\xFF" + "rest of a fake jpeg body"

func multipartImageBody(t *testing.T, fieldName, content string) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	part, err := w.CreateFormFile(fieldName, "photo.jpg")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := io.WriteString(part, content); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	return body, w.FormDataContentType()
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorResponse {
	t.Helper()
	var out errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode error body: %v (body=%s)", err, rec.Body.String())
	}
	return out
}

// ---- POST /api/drafts ----

func TestHandleCreateDraft_Success(t *testing.T) {
	analyzer := &fakeAnalyzer{result: &ai.DraftResult{
		Category: "phone",
		Claims: []ai.Claim{
			{Field: "item_type", Value: "Phone", Source: "visible", Evidence: nil},
		},
	}}
	var gotClaims []rules.Claim
	st := &fakeStore{createFn: func(ctx context.Context, in store.NewListing) (*listing.Listing, error) {
		gotClaims = in.Claims
		return &listing.Listing{ID: validUUID, Status: "reviewing", Category: in.Category, AIMode: in.AIMode}, nil
	}}
	s := NewServer(st, analyzer, "mock", "")

	body, contentType := multipartImageBody(t, "image", jpegSignature)
	req := httptest.NewRequest(http.MethodPost, "/api/drafts", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()

	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body=%s", rec.Code, rec.Body.String())
	}
	var got listing.Listing
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.ID != validUUID || got.Category != "phone" {
		t.Errorf("got = %+v", got)
	}
	if len(gotClaims) == 0 {
		t.Errorf("rules.Apply result never reached the store")
	}
}

func TestHandleCreateDraft_MissingImageField(t *testing.T) {
	s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")
	body, contentType := multipartImageBody(t, "not_image", jpegSignature)
	req := httptest.NewRequest(http.MethodPost, "/api/drafts", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()

	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if got := decodeError(t, rec).Error.Code; got != "invalid_file" {
		t.Errorf("code = %q, want invalid_file", got)
	}
}

func TestHandleCreateDraft_NotAnImage(t *testing.T) {
	s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")
	body, contentType := multipartImageBody(t, "image", "this is just plain text, not an image")
	req := httptest.NewRequest(http.MethodPost, "/api/drafts", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()

	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if got := decodeError(t, rec).Error.Code; got != "invalid_file" {
		t.Errorf("code = %q, want invalid_file", got)
	}
}

func TestHandleCreateDraft_TooLargeForRequest(t *testing.T) {
	s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")
	// Exceeds even the buffered request cap, so http.MaxBytesReader itself rejects it.
	big := jpegSignature + strings.Repeat("x", maxRequestBytes+1)
	body, contentType := multipartImageBody(t, "image", big)
	req := httptest.NewRequest(http.MethodPost, "/api/drafts", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()

	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413, body=%s", rec.Code, rec.Body.String())
	}
	if got := decodeError(t, rec).Error.Code; got != "file_too_large" {
		t.Errorf("code = %q, want file_too_large", got)
	}
}

func TestHandleCreateDraft_ImageOverImageLimitButWithinRequestBuffer(t *testing.T) {
	s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")
	// Over the 5 MB image limit, but still comfortably under maxRequestBytes once multipart
	// overhead is added, so http.MaxBytesReader lets it through and the explicit image-size
	// check below has to catch it instead.
	data := jpegSignature + strings.Repeat("x", maxImageBytes+200*1024)
	body, contentType := multipartImageBody(t, "image", data)
	req := httptest.NewRequest(http.MethodPost, "/api/drafts", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()

	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413, body=%s", rec.Code, rec.Body.String())
	}
	if got := decodeError(t, rec).Error.Code; got != "file_too_large" {
		t.Errorf("code = %q, want file_too_large", got)
	}
}

func TestHandleCreateDraft_ImageJustUnderLimitSucceeds(t *testing.T) {
	analyzer := &fakeAnalyzer{result: &ai.DraftResult{Category: "phone"}}
	st := &fakeStore{createFn: func(ctx context.Context, in store.NewListing) (*listing.Listing, error) {
		return &listing.Listing{ID: validUUID, Status: "reviewing", Category: in.Category, AIMode: in.AIMode}, nil
	}}
	s := NewServer(st, analyzer, "mock", "")

	// Just under the 5 MB image limit; multipart overhead alone used to be enough to push a
	// request like this over a single 5 MB http.MaxBytesReader cap and get it wrongly rejected.
	data := jpegSignature + strings.Repeat("x", maxImageBytes-1024)
	body, contentType := multipartImageBody(t, "image", data)
	req := httptest.NewRequest(http.MethodPost, "/api/drafts", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()

	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandleCreateDraft_AIErrors(t *testing.T) {
	tests := []struct {
		code       string
		wantStatus int
	}{
		{ai.CodeBadOutput, http.StatusBadGateway},
		{ai.CodeUnavailable, http.StatusServiceUnavailable},
		{ai.CodeTimeout, http.StatusGatewayTimeout},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			analyzer := &fakeAnalyzer{err: &ai.Error{Code: tt.code, Err: errors.New("boom")}}
			s := NewServer(&fakeStore{}, analyzer, "gemini", "test-model")

			body, contentType := multipartImageBody(t, "image", jpegSignature)
			req := httptest.NewRequest(http.MethodPost, "/api/drafts", body)
			req.Header.Set("Content-Type", contentType)
			rec := httptest.NewRecorder()

			s.Routes().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := decodeError(t, rec).Error.Code; got != tt.code {
				t.Errorf("code = %q, want %q", got, tt.code)
			}
		})
	}
}

// ---- GET /api/listings/{id} ----

func TestHandleGetListing_Success(t *testing.T) {
	st := &fakeStore{getFn: func(ctx context.Context, id string) (*listing.Listing, error) {
		return &listing.Listing{ID: id, Status: "reviewing", Category: "phone", AIMode: "mock"}, nil
	}}
	s := NewServer(st, &fakeAnalyzer{}, "mock", "")

	req := httptest.NewRequest(http.MethodGet, "/api/listings/"+validUUID, nil)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
	}
}

func TestHandleGetListing_MalformedID(t *testing.T) {
	s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")

	req := httptest.NewRequest(http.MethodGet, "/api/listings/not-a-uuid", nil)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if got := decodeError(t, rec).Error.Code; got != "not_found" {
		t.Errorf("code = %q, want not_found", got)
	}
}

func TestHandleGetListing_NotFound(t *testing.T) {
	st := &fakeStore{getFn: func(ctx context.Context, id string) (*listing.Listing, error) {
		return nil, store.ErrNotFound
	}}
	s := NewServer(st, &fakeAnalyzer{}, "mock", "")

	req := httptest.NewRequest(http.MethodGet, "/api/listings/"+validUUID, nil)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if got := decodeError(t, rec).Error.Code; got != "not_found" {
		t.Errorf("code = %q, want not_found", got)
	}
}

// ---- PUT /api/listings/{id} ----

func TestHandleConfirmListing_Success(t *testing.T) {
	st := &fakeStore{confirmFn: func(ctx context.Context, id string, secondsSpent int, actions []listing.ConfirmAction, requesterID *string) (string, string, error) {
		if secondsSpent != 95 || len(actions) != 1 || actions[0].Action != "accept" {
			t.Errorf("unexpected args: secondsSpent=%d actions=%+v", secondsSpent, actions)
		}
		return "Phone Samsung", "Item type: Phone", nil
	}}
	s := NewServer(st, &fakeAnalyzer{}, "mock", "")

	reqBody := `{"secondsSpent":95,"claims":[{"id":"c1","action":"accept","value":""}]}`
	req := httptest.NewRequest(http.MethodPut, "/api/listings/"+validUUID, strings.NewReader(reqBody))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
	}
	var got confirmResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Status != "confirmed" || got.Title != "Phone Samsung" {
		t.Errorf("got = %+v", got)
	}
}

func TestHandleConfirmListing_MalformedBody(t *testing.T) {
	s := NewServer(&fakeStore{}, &fakeAnalyzer{}, "mock", "")

	req := httptest.NewRequest(http.MethodPut, "/api/listings/"+validUUID, strings.NewReader("{not json"))
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if got := decodeError(t, rec).Error.Code; got != "invalid_request" {
		t.Errorf("code = %q, want invalid_request", got)
	}
}

func TestHandleConfirmListing_Errors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"not found", store.ErrNotFound, http.StatusNotFound, "not_found"},
		{"forbidden (not the owner)", store.ErrForbidden, http.StatusNotFound, "not_found"},
		{"already confirmed", store.ErrAlreadyConfirmed, http.StatusConflict, "already_confirmed"},
		{"invalid_request", &listing.ConfirmError{Code: "invalid_request", Message: "x"}, http.StatusBadRequest, "invalid_request"},
		{"invalid_action", &listing.ConfirmError{Code: "invalid_action", Message: "x"}, http.StatusUnprocessableEntity, "invalid_action"},
		{"invalid_value", &listing.ConfirmError{Code: "invalid_value", Message: "x"}, http.StatusUnprocessableEntity, "invalid_value"},
		{"unresolved_claims", &listing.ConfirmError{Code: "unresolved_claims", Message: "x"}, http.StatusUnprocessableEntity, "unresolved_claims"},
		{"missing_required", &listing.ConfirmError{Code: "missing_required", Message: "x"}, http.StatusUnprocessableEntity, "missing_required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := &fakeStore{confirmFn: func(ctx context.Context, id string, secondsSpent int, actions []listing.ConfirmAction, requesterID *string) (string, string, error) {
				return "", "", tt.err
			}}
			s := NewServer(st, &fakeAnalyzer{}, "mock", "")

			reqBody := `{"secondsSpent":0,"claims":[]}`
			req := httptest.NewRequest(http.MethodPut, "/api/listings/"+validUUID, strings.NewReader(reqBody))
			rec := httptest.NewRecorder()
			s.Routes().ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if got := decodeError(t, rec).Error.Code; got != tt.wantCode {
				t.Errorf("code = %q, want %q", got, tt.wantCode)
			}
		})
	}
}

// ---- /healthz ----

func TestHandleHealthz_Degraded(t *testing.T) {
	st := &fakeStore{pingErr: errors.New("db down")}
	s := NewServer(st, &fakeAnalyzer{}, "mock", "")

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (healthz always 200)", rec.Code)
	}
	var got healthzResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Status != "degraded" || got.DB != "error" {
		t.Errorf("got = %+v", got)
	}
}

func TestSniffImageType(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
		ok   bool
	}{
		{"jpeg", []byte{0xFF, 0xD8, 0xFF, 0x00}, "image/jpeg", true},
		{"png", []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00}, "image/png", true},
		{"webp", append([]byte("RIFF\x00\x00\x00\x00WEBP"), 0x00), "image/webp", true},
		{"plain text", []byte("hello world"), "", false},
		{"empty", []byte{}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := sniffImageType(tt.data)
			if ok != tt.ok || got != tt.want {
				t.Errorf("sniffImageType() = (%q, %v), want (%q, %v)", got, ok, tt.want, tt.ok)
			}
		})
	}
}
