package http

import (
	"errors"
	"log/slog"
	"net/http"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/response"
)

// writeUsecaseError translates a business error into an HTTP answer. Unexpected errors are logged, and never shown to the caller.
func writeUsecaseError(rw http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, adsdao.ErrNotFound):
		response.Error(rw, http.StatusNotFound, "AD_NOT_FOUND", "no ad exists with this id")
	case errors.Is(err, usecase.ErrNotOwner):
		response.Error(rw, http.StatusForbidden, "NOT_AD_OWNER", "only the owner of an ad can delete it")
	default:
		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		response.Error(rw, http.StatusInternalServerError, "INTERNAL_ERROR", "unexpected server error")
	}
}
