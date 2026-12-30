package httpapi

import (
	"log"
	"net/http"
	"strconv"

	"listing-assistant/api/internal/listing"
	"listing-assistant/api/internal/market"
)

// ---- GET /api/market ----

type marketListResponse struct {
	Listings   []listing.Listing `json:"listings"`
	Page       int               `json:"page"`
	PageSize   int               `json:"pageSize"`
	TotalCount int               `json:"totalCount"`
}

func (s *Server) handleListMarket(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	keyword, ok := market.NormalizeKeyword(q.Get("q"))
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "q must be 100 characters or fewer")
		return
	}

	sortOrder, ok := market.ValidateSort(q.Get("sort"))
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", `sort must be "newest" or "price"`)
		return
	}

	page := 1
	if raw := q.Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			writeError(w, http.StatusBadRequest, "invalid_request", "page must be a positive integer")
			return
		}
		page = n
	}

	listings, total, err := s.Store.ListMarketListings(r.Context(), keyword, q.Get("category"), sortOrder, page)
	if err != nil {
		log.Printf("httpapi: list market: %v", err)
		writeError(w, http.StatusInternalServerError, "internal", "could not load the marketplace")
		return
	}

	writeJSON(w, http.StatusOK, marketListResponse{
		Listings:   listings,
		Page:       page,
		PageSize:   market.PageSize,
		TotalCount: total,
	})
}
