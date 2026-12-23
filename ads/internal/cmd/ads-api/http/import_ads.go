package http

import (
	"fmt"
	"net/http"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/response"
)

type importAdsBody struct {
	Ads []createAdBody `json:"ads"`
}

type importAdsResponse struct {
	IDs []int64 `json:"ids"`
}

// handlerImportAds serves POST /ads/import.
func handlerImportAds(importAds usecase.ImportAdsFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		var body importAdsBody
		if err := decodeBody(rw, r, &body); err != nil {
			writeBodyError(rw, err)
			return
		}

		ads := make([]usecase.ImportedAd, 0, len(body.Ads))

		for i, item := range body.Ads {
			priceCents, err := item.cents()
			if err != nil {
				response.FieldError(rw, fmt.Sprintf("ads[%d].price", i), err.Error())
				return
			}

			ads = append(ads, usecase.ImportedAd{Title: item.Title, PriceCents: priceCents, PhotoURL: item.PhotoURL})
		}

		adIDs, err := importAds(r.Context(), usecase.ImportAdsRequest{
			OwnerID:        middleware.UserIDFromRequest(r),
			IdempotencyKey: r.Header.Get("Idempotency-Key"),
			Ads:            ads,
		})
		if err != nil {
			writeUsecaseError(rw, r, err)
			return
		}

		ids := make([]int64, 0, len(adIDs))
		for _, id := range adIDs {
			ids = append(ids, int64(id))
		}

		response.JSON(rw, http.StatusCreated, importAdsResponse{IDs: ids})
	}
}
