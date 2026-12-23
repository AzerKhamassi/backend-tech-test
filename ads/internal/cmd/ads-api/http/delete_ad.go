package http

import (
	"net/http"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/response"
)

// handlerDeleteAd serves DELETE /ads/{adID}.
func handlerDeleteAd(deleteAd usecase.DeleteAdFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		adID, err := adIDFromURL(r)
		if err != nil {
			response.FieldError(rw, "adID", err.Error())
			return
		}

		err = deleteAd(r.Context(), usecase.DeleteAdRequest{ID: adID, CallerID: middleware.UserIDFromRequest(r)})
		if err != nil {
			writeUsecaseError(rw, r, err)
			return
		}

		rw.WriteHeader(http.StatusNoContent)
	}
}
