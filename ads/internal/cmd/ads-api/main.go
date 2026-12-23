package main

import (
	"context"
	"log/slog"
	"os"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/postgres"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/http"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/users"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/httpserver"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
	usersapi "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg/api"
)

func main() {
	slog.SetDefault(slog.New(middleware.LogHandler{Handler: slog.NewJSONHandler(os.Stdout, nil)}))

	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()
	cfg := Load()

	adDAO, err := postgres.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() {
		if err := adDAO.Close(); err != nil {
			slog.Error("unable to close the database", "error", err)
		}
	}()

	usersClient := users.NewCachedClient(usersapi.NewClient(cfg.IdentityURL, cfg.IdentityTimeout))

	router := http.NewRouter(http.Usecases{
		CreateAd:      usecase.NewCreateAdFunc(adDAO),
		GetAd:         usecase.NewGetAdByIDFunc(adDAO, usersClient),
		DeleteAd:      usecase.NewDeleteAdFunc(adDAO),
		ImportAds:     usecase.NewImportAdsFunc(adDAO),
		ListAds:       usecase.NewListAdsFunc(adDAO),
		CheckDatabase: adDAO.Ping,
	})

	return httpserver.Run(ctx, cfg.HTTPAddr, router)
}
