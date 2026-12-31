package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"listing-assistant/api/internal/listing"
	"listing-assistant/api/internal/store"
)

// ---- GET /api/listings/{id}/photo ----

func (s *Server) handleGetListingPhoto(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
		return
	}

	data, contentType, ownerID, marketStatus, err := s.Store.GetListingPhoto(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "listing not found")
			return
		}
		log.Printf("httpapi: get listing photo: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "could not load photo")
		return
	}

	// Same visibility rule as GET /api/listings/{id}: owner always, everyone else only once published.
	user, _ := s.currentUser(r)
	isOwner := ownerID != nil && user != nil && user.ID == *ownerID
	if !isOwner && marketStatus != listing.MarketPublished {
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
		return
	}

	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// ---- POST /api/listings/{id}/publish ----

type publishRequest struct {
	PriceBaht int `json:"priceBaht"`
}

func (s *Server) handlePublishListing(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
		return
	}

	user, err := s.currentUser(r)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
		return
	}

	var req publishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed request body")
		return
	}
	if !listing.ValidatePriceBaht(req.PriceBaht) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_price",
			"price must be an integer between 1 and 10,000,000 baht")
		return
	}

	l, err := s.Store.PublishListing(r.Context(), id, user.ID, req.PriceBaht)
	if err != nil {
		writeListingMutationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// ---- PATCH /api/listings/{id}/price ----

type setPriceRequest struct {
	PriceBaht int `json:"priceBaht"`
}

func (s *Server) handleSetListingPrice(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
		return
	}

	user, err := s.currentUser(r)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
		return
	}

	var req setPriceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "malformed request body")
		return
	}
	if !listing.ValidatePriceBaht(req.PriceBaht) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_price",
			"price must be an integer between 1 and 10,000,000 baht")
		return
	}

	l, err := s.Store.SetListingPrice(r.Context(), id, user.ID, req.PriceBaht)
	if err != nil {
		writeListingMutationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

// ---- POST /api/listings/{id}/hide and /show ----

func (s *Server) handleHideListing(w http.ResponseWriter, r *http.Request) {
	s.setMarketStatus(w, r, listing.MarketHidden)
}

func (s *Server) handleShowListing(w http.ResponseWriter, r *http.Request) {
	s.setMarketStatus(w, r, listing.MarketPublished)
}

func (s *Server) setMarketStatus(w http.ResponseWriter, r *http.Request, newStatus string) {
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
		return
	}

	user, err := s.currentUser(r)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
		return
	}

	l, err := s.Store.SetListingMarketStatus(r.Context(), id, user.ID, newStatus)
	if err != nil {
		writeListingMutationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

func writeListingMutationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusNotFound, "not_found", "listing not found")
	case errors.Is(err, store.ErrNotConfirmed):
		writeError(w, http.StatusUnprocessableEntity, "not_confirmed", "listing must be confirmed first")
	case errors.Is(err, store.ErrNotPublished):
		writeError(w, http.StatusUnprocessableEntity, "not_published", "listing must be published first")
	default:
		log.Printf("httpapi: listing mutation: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "could not update listing")
	}
}

// ---- GET /api/me/listings ----

type myListingsResponse struct {
	Listings []listing.Listing `json:"listings"`
}

func (s *Server) handleMyListings(w http.ResponseWriter, r *http.Request) {
	user, err := s.currentUser(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "not logged in")
		return
	}

	listings, err := s.Store.ListOwnerListings(r.Context(), user.ID)
	if err != nil {
		log.Printf("httpapi: list owner listings: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "could not load listings")
		return
	}
	writeJSON(w, http.StatusOK, myListingsResponse{Listings: listings})
}
