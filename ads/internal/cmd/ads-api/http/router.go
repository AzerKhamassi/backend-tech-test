package http

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/response"
)

// Usecases groups the business functions the HTTP layer depends on.
type Usecases struct {
	ListAds   usecase.ListAdsFunc
	GetAd     usecase.GetAdByIDFunc
	CreateAd  usecase.CreateAdFunc
	DeleteAd  usecase.DeleteAdFunc
	ImportAds usecase.ImportAdsFunc
	// CheckDatabase tells whether the database is reachable.
	CheckDatabase func(ctx context.Context) error
}

// NewRouter wires the routes of the API.
func NewRouter(usecases Usecases) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /ads", handlerListAds(usecases.ListAds))
	mux.Handle("GET /ads/{adID}", handlerGetAd(usecases.GetAd))
	mux.Handle("POST /ads", middleware.RequireAuth(handlerCreateAd(usecases.CreateAd)))
	mux.Handle("DELETE /ads/{adID}", middleware.RequireAuth(handlerDeleteAd(usecases.DeleteAd)))
	mux.Handle("POST /ads/import", middleware.RequireAuth(handlerImportAds(usecases.ImportAds)))

	// Tells whether the process is alive: when it fails, restart it. A database outage must not restart the API in a loop.
	mux.HandleFunc("GET /health", func(rw http.ResponseWriter, _ *http.Request) {
		rw.WriteHeader(http.StatusOK)
	})

	// Tells whether the API can serve requests: when it fails, stop sending traffic to it.
	mux.HandleFunc("GET /health/ready", func(rw http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()

		if err := usecases.CheckDatabase(ctx); err != nil {
			slog.WarnContext(ctx, "not ready", "error", err)
			response.Error(rw, http.StatusServiceUnavailable, "NOT_READY", "the database is unreachable")
			return
		}

		rw.WriteHeader(http.StatusOK)
	})

	return middleware.RequestLog(mux)
}
