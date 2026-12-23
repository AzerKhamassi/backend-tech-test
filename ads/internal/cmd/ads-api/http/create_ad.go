package http

import (
	"errors"
	"net/http"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/response"
)

type createAdBody struct {
	Title string `json:"title"`
	// Price and PriceCents are pointers to tell a missing price from a free ad.
	Price *float64 `json:"price"`
	// Deprecated: kept for the apps that do not send price yet.
	PriceCents *int64 `json:"price_cents"`
	PhotoURL   string `json:"photo_url"`
}

// cents returns the price of the ad, given in one field or the other.
func (b createAdBody) cents() (int64, error) {
	switch {
	case b.Price != nil && b.PriceCents != nil:
		return 0, errors.New("cannot be combined with price_cents")
	case b.Price != nil:
		return eurosToCents(*b.Price)
	case b.PriceCents != nil:
		return *b.PriceCents, nil
	default:
		return 0, errors.New("is required")
	}
}

type createAdResponse struct {
	ID int64 `json:"id"`
}

// handlerCreateAd serves POST /ads.
func handlerCreateAd(createAd usecase.CreateAdFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		var body createAdBody
		if err := decodeBody(rw, r, &body); err != nil {
			writeBodyError(rw, err)
			return
		}

		priceCents, err := body.cents()
		if err != nil {
			response.FieldError(rw, "price", err.Error())
			return
		}

		adID, err := createAd(r.Context(), usecase.CreateAdRequest{
			Title:      body.Title,
			PriceCents: priceCents,
			PhotoURL:   body.PhotoURL,
			OwnerID:    middleware.UserIDFromRequest(r),
		})
		if err != nil {
			writeUsecaseError(rw, r, err)
			return
		}

		rw.Header().Set("Location", "/ads/"+adID.String())
		response.JSON(rw, http.StatusCreated, createAdResponse{ID: int64(adID)})
	}
}
