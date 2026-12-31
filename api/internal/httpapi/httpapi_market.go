package httpapi

import (
	"fmt"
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

	category := q.Get("category")
	if !market.ValidText(q.Get("q")) || !market.ValidText(category) {
		writeError(w, http.StatusBadRequest, "invalid_request", "q and category must be plain text")
		return
	}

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
		if err != nil || n < 1 || n > market.MaxPage {
			writeError(w, http.StatusBadRequest, "invalid_request",
				fmt.Sprintf("page must be a whole number from 1 to %d", market.MaxPage))
			return
		}
		page = n
	}

	listings, total, err := s.Store.ListMarketListings(r.Context(), keyword, category, sortOrder, page)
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
