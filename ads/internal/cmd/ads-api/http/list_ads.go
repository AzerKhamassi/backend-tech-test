package http

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/response"
)

type listAdsItem struct {
	ID    int64   `json:"id"`
	Title string  `json:"title"`
	Price float64 `json:"price"`
	// Deprecated: kept for the apps that do not read price yet.
	PriceCents int64     `json:"price_cents"`
	PhotoURL   string    `json:"photo_url"`
	UserID     string    `json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type listAdsResponse struct {
	Ads []listAdsItem `json:"ads"`
	// NextCursor is absent on the last page.
	NextCursor string `json:"next_cursor,omitempty"`
}

func adToListAdsItem(a domain.Ad) listAdsItem {
	return listAdsItem{
		ID:         int64(a.ID),
		Title:      a.Title,
		Price:      centsToEuros(a.Price),
		PriceCents: a.Price,
		PhotoURL:   a.PhotoURL,
		UserID:     a.UserID.String(),
		CreatedAt:  a.CreatedAt.UTC(),
	}
}

func handlerListAds(listAds usecase.ListAdsFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()

		// PostgreSQL refuses these characters, which would otherwise end up as a 500.
		if title := q.Get("title"); !utf8.ValidString(title) || strings.ContainsRune(title, 0) {
			response.FieldError(rw, "title", "must be valid text")
			return
		}

		if userID := q.Get("user_id"); !utf8.ValidString(userID) || strings.ContainsRune(userID, 0) {
			response.FieldError(rw, "user_id", "must be valid text")
			return
		}

		req := usecase.ListAdsRequest{
			Title: q.Get("title"),
		}

		if raw := q.Get("user_id"); raw != "" {
			ownerID := domain.UserID(raw)
			req.OwnerID = ownerID
		}

		var (
			faultyParam string
			err         error
		)

		if req.MinPriceCents, faultyParam, err = priceFilter(q, "min_price", "min_price_cents"); err != nil {
			response.FieldError(rw, faultyParam, err.Error())
			return
		}

		if req.MaxPriceCents, faultyParam, err = priceFilter(q, "max_price", "max_price_cents"); err != nil {
			response.FieldError(rw, faultyParam, err.Error())
			return
		}

		if req.Limit, err = pageLimit(q); err != nil {
			response.FieldError(rw, "limit", err.Error())
			return
		}

		if req.After, err = pageCursor(q); err != nil {
			response.FieldError(rw, "cursor", err.Error())
			return
		}

		page, err := listAds(r.Context(), req)
		if err != nil {
			writeUsecaseError(rw, r, err)
			return
		}

		items := make([]listAdsItem, 0, len(page.Ads))
		for _, a := range page.Ads {
			items = append(items, adToListAdsItem(a))
		}

		body := listAdsResponse{Ads: items}
		if page.Next != nil {
			body.NextCursor = encodeCursor(*page.Next)
		}

		response.JSON(rw, http.StatusOK, body)
	}
}
