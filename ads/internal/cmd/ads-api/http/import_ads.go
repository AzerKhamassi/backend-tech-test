package http

import (
	"fmt"
	"net/http"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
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

func handlerImportAds(createAd usecase.CreateAdFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		var body importAdsBody
		if err := decodeBody(r, &body); err != nil {
			response.Error(rw, http.StatusBadRequest, "INVALID_BODY", err.Error())
			return
		}

		ownerID := domain.UserID(middleware.UserIDFromRequest(r))
		ads := make([]usecase.CreateAdRequest, 0, len(body.Ads))

		for i, item := range body.Ads {
			priceCents, err := item.cents()
			if err != nil {
				response.FieldError(rw, fmt.Sprintf("ads[%d].price", i), err.Error())
				return
			}

			ads = append(ads, usecase.CreateAdRequest{
				Title:      item.Title,
				PriceCents: priceCents,
				PhotoURL:   item.PhotoURL,
				OwnerID:    ownerID,
			})
		}

		ids := make([]int64, 0, len(ads))

		for _, ad := range ads {
			adID, err := createAd(r.Context(), ad)
			if err != nil {
				writeUsecaseError(rw, r, err)
				return
			}

			ids = append(ids, int64(adID))
		}

		response.JSON(rw, http.StatusCreated, importAdsResponse{IDs: ids})
	}
}
