// Package httpapi is the API's HTTP layer, per docs/api.md
package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"time"

	"listing-assistant/api/internal/ai"
	"listing-assistant/api/internal/auth"
	"listing-assistant/api/internal/listing"
	"listing-assistant/api/internal/market"
	"listing-assistant/api/internal/photo"
	"listing-assistant/api/internal/rules"
	"listing-assistant/api/internal/store"
)

const (
	// maxImageBytes is the maximum image size per docs/api.md (5 MB)
	maxImageBytes = 5 << 20
	// maxRequestBytes bounds the whole multipart request body. It's larger than maxImageBytes to leave
	// room for multipart headers/boundaries, which http.MaxBytesReader counts as part of the body too;
	// the image itself is still checked against maxImageBytes after it's read.
	maxRequestBytes = maxImageBytes + (1 << 20)
)

// Pinger checks whether the database is still reachable
type Pinger interface {
	Ping(ctx context.Context) error
}

// DataStore is httpapi's dependency on the DB layer, kept as its own interface so handlers
// can be unit-tested with a fake instead of a real Postgres
type DataStore interface {
	Pinger
	CreateListing(ctx context.Context, in store.NewListing) (*listing.Listing, error)
	GetListing(ctx context.Context, id string) (*listing.Listing, error)
	ConfirmListing(ctx context.Context, id string, secondsSpent int, actions []listing.ConfirmAction, requesterID *string) (title, description string, err error)

	GetListingPhoto(ctx context.Context, id string) (data []byte, contentType string, ownerID *string, marketStatus string, err error)
	PublishListing(ctx context.Context, id, requesterID string, priceBaht int) (*listing.Listing, error)
	SetListingPrice(ctx context.Context, id, requesterID string, priceBaht int) (*listing.Listing, error)
	SetListingMarketStatus(ctx context.Context, id, requesterID, newStatus string) (*listing.Listing, error)
	ListOwnerListings(ctx context.Context, ownerID string) ([]listing.Listing, error)
	ListMarketListings(ctx context.Context, keyword, category string, sortOrder market.Sort, page int) (results []listing.Listing, total int, err error)

	CreateUser(ctx context.Context, email, passwordHash, displayName, role string) (*auth.User, error)
	VerifyLogin(ctx context.Context, email, password string) (*auth.User, error)
	CreateSession(ctx context.Context, userID string) (token string, expiresAt time.Time, err error)
	GetSessionUser(ctx context.Context, token string) (*auth.User, error)
	DeleteSession(ctx context.Context, token string) error
}

type Server struct {
	Store       DataStore
	Analyzer    ai.Analyzer
	AIMode      string
	GeminiModel string // empty when AIMode != "gemini"
}

func NewServer(db DataStore, analyzer ai.Analyzer, aiMode, geminiModel string) *Server {
	return &Server{Store: db, Analyzer: analyzer, AIMode: aiMode, GeminiModel: geminiModel}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("POST /api/drafts", s.handleCreateDraft)
	mux.HandleFunc("GET /api/listings/{id}", s.handleGetListing)
	mux.HandleFunc("PUT /api/listings/{id}", s.handleConfirmListing)
	mux.HandleFunc("GET /api/listings/{id}/photo", s.handleGetListingPhoto)
	mux.HandleFunc("POST /api/listings/{id}/publish", s.handlePublishListing)
	mux.HandleFunc("PATCH /api/listings/{id}/price", s.handleSetListingPrice)
	mux.HandleFunc("POST /api/listings/{id}/hide", s.handleHideListing)
	mux.HandleFunc("POST /api/listings/{id}/show", s.handleShowListing)
	mux.HandleFunc("GET /api/me/listings", s.handleMyListings)
	mux.HandleFunc("GET /api/market", s.handleListMarket)
	mux.HandleFunc("POST /api/auth/register", s.handleRegister)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/auth/me", s.handleMe)
	return mux
}

type healthzResponse struct {
	Status string `json:"status"`
	DB     string `json:"db"`
	AIMode string `json:"aiMode"`
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	dbStatus := "ok"
	status := "ok"
	if err := s.Store.Ping(r.Context()); err != nil {
		dbStatus = "error"
		status = "degraded"
	}

	writeJSON(w, http.StatusOK, healthzResponse{
		Status: status,
		DB:     dbStatus,
		AIMode: s.AIMode,
	})
}

// ---- POST /api/drafts ----

func (s *Server) handleCreateDraft(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)

	if err := r.ParseMultipartForm(maxRequestBytes); err != nil {
		if isTooLarge(err) {
			writeError(w, http.StatusRequestEntityTooLarge, "file_too_large", "image exceeds 5 MB")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_file", "could not parse multipart form")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_file", "image field is required")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		if isTooLarge(err) {
			writeError(w, http.StatusRequestEntityTooLarge, "file_too_large", "image exceeds 5 MB")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_file", "could not read image")
		return
	}
	if len(data) > maxImageBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "file_too_large", "image exceeds 5 MB")
		return
	}

	mimeType, ok := sniffImageType(data)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_file", "image must be jpeg, png, or webp")
		return
	}

	start := time.Now()
	result, err := s.Analyzer.Analyze(r.Context(), data, mimeType)
	latencyMs := int(time.Since(start).Milliseconds())
	if err != nil {
		writeAIError(w, err)
		return
	}

	category, claims := rules.Apply(result.Category, result.Claims)

	var modelName *string
	if s.AIMode == "gemini" && s.GeminiModel != "" {
		modelName = &s.GeminiModel
	}

	in := store.NewListing{
		Category:  category,
		AIMode:    s.AIMode,
		ModelName: modelName,
		LatencyMs: &latencyMs,
		Claims:    claims,
	}

	// The photo is only ever persisted for a logged-in seller, who can later price and publish
	// it; an anonymous draft keeps v1's behavior of never storing the image.
	if user, err := s.currentUser(r); err == nil {
		processed, err := photo.Process(data, mimeType)
		if err != nil {
			log.Printf("httpapi: process photo: %v", err)
			message := "could not process image"
			if errors.Is(err, photo.ErrTooLarge) {
				message = "image dimensions are too large"
			}
			writeError(w, http.StatusBadRequest, "invalid_file", message)
			return
		}
		in.OwnerID = &user.ID
		in.PhotoData = processed
		in.PhotoContentType = photo.OutputContentType
	}

	l, err := s.Store.CreateListing(r.Context(), in)
	if err != nil {
		log.Printf("httpapi: create listing: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "could not save listing")
		return
	}

	writeJSON(w, http.StatusCreated, l)
}

func isTooLarge(err error) bool {
	var maxErr *http.MaxBytesError
	return errors.As(err, &maxErr)
}

func writeAIError(w http.ResponseWriter, err error) {
	log.Printf("httpapi: ai error: %v", err)

	var aiErr *ai.Error
	if errors.As(err, &aiErr) {
		switch aiErr.Code {
		case ai.CodeBadOutput:
			writeError(w, http.StatusBadGateway, ai.CodeBadOutput, "AI returned output we could not use")
			return
		case ai.CodeUnavailable:
			writeError(w, http.StatusServiceUnavailable, ai.CodeUnavailable, "AI service is unavailable")
			return
		case ai.CodeTimeout:
			writeError(w, http.StatusGatewayTimeout, ai.CodeTimeout, "AI service timed out")
			return
		}
	}
	writeError(w, http.StatusInternalServerError, "internal", "unexpected AI error")
}

// sniffImageType checks the file type from its content (not the extension or the client-sent Content-Type).
// net/http.DetectContentType doesn't recognize webp, so all 3 signatures are checked by hand.
func sniffImageType(data []byte) (string, bool) {
	switch {
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "image/jpeg", true
	case len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}):
		return "image/png", true
	case len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp", true
	default:
		return "", false
	}
}

// ---- GET /api/listings/{id} ----

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (s *Server) handleGetListing(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
		return
	}

	l, err := s.Store.GetListing(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "listing not found")
			return
		}
		log.Printf("httpapi: get listing: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "could not load listing")
		return
	}

	// An anonymous (ownerless) listing stays open to anyone, matching v1. An owned listing is
	// visible to its owner always, and to everyone else only once published (the public
	// marketplace detail page); otherwise it's reported as not_found, so a stranger can't tell
	// an unpublished or hidden listing exists.
	user, _ := s.currentUser(r)
	if l.OwnerID != nil {
		l.IsOwner = user != nil && user.ID == *l.OwnerID
		if !l.IsOwner && l.MarketStatus != listing.MarketPublished {
			writeError(w, http.StatusNotFound, "not_found", "listing not found")
			return
		}
		// Claims hold what the seller rejected and the AI's evidence. Buyers only get what
		// the seller confirmed: the title and description.
		if !l.IsOwner {
			l.Claims = []listing.Claim{}
		}
	}

	writeJSON(w, http.StatusOK, l)
}

// ---- PUT /api/listings/{id} ----

type confirmRequest struct {
	SecondsSpent int `json:"secondsSpent"`
	Claims       []struct {
		ID     string `json:"id"`
		Action string `json:"action"`
		Value  string `json:"value"`
	} `json:"claims"`
}

type confirmResponse struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (s *Server) handleConfirmListing(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
		return
	}

	var req confirmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed request body")
		return
	}

	actions := make([]listing.ConfirmAction, len(req.Claims))
	for i, c := range req.Claims {
		actions[i] = listing.ConfirmAction{ID: c.ID, Action: c.Action, Value: c.Value}
	}

	var requesterID *string
	if user, err := s.currentUser(r); err == nil {
		requesterID = &user.ID
	}

	title, description, err := s.Store.ConfirmListing(r.Context(), id, req.SecondsSpent, actions, requesterID)
	if err != nil {
		writeConfirmError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, confirmResponse{
		ID:          id,
		Status:      listing.StatusConfirmed,
		Title:       title,
		Description: description,
	})
}

func writeConfirmError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrForbidden):
		// A non-owner gets the same not_found as a listing that doesn't exist.
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
	case errors.Is(err, store.ErrAlreadyConfirmed):
		writeError(w, http.StatusConflict, "already_confirmed", "listing is already confirmed")
	default:
		var confirmErr *listing.ConfirmError
		if errors.As(err, &confirmErr) {
			writeError(w, confirmHTTPStatus(confirmErr.Code), confirmErr.Code, confirmErr.Message)
			return
		}
		log.Printf("httpapi: confirm listing: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "could not confirm listing")
	}
}

func confirmHTTPStatus(code string) int {
	if code == "invalid_request" {
		return http.StatusBadRequest
	}
	return http.StatusUnprocessableEntity // invalid_action, invalid_value, unresolved_claims, missing_required
}

// ---- helpers ----

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: errorBody{Code: code, Message: message}})
}
