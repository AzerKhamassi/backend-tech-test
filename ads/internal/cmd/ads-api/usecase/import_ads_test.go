package usecase_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	testifymock "github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestImportAds(t *testing.T) {
	ctx := t.Context()
	bike := usecase.ImportedAd{Title: "bike", PriceCents: 5000, PhotoURL: "https://example.com/bike.jpg"}
	car := usecase.ImportedAd{Title: "car", PriceCents: 200000, PhotoURL: "https://example.com/car.jpg"}
	stored := func(ad usecase.ImportedAd) adsdao.CreateAdRequest {
		return adsdao.CreateAdRequest{Title: ad.Title, PriceCents: ad.PriceCents, PhotoURL: ad.PhotoURL, OwnerID: ownerID}
	}
	key := adsdao.ImportKey{OwnerID: ownerID, IdempotencyKey: "key-1"}
	boom := errors.New("db down")

	t.Run("creates every ad in one transaction", func(t *testing.T) {
		m := mock.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("CreateAd", ctx, stored(bike)).Return(domain.AdID(1), nil)
		m.On("CreateAd", ctx, stored(car)).Return(domain.AdID(2), nil)
		m.On("Commit").Return(nil)
		m.On("Rollback").Return(nil)

		ids, err := usecase.NewImportAdsFunc(m)(ctx, usecase.ImportAdsRequest{OwnerID: ownerID, Ads: []usecase.ImportedAd{bike, car}})

		require.NoError(t, err)
		assert.Equal(t, []domain.AdID{1, 2}, ids)
	})

	t.Run("commits nothing when one ad fails", func(t *testing.T) {
		m := mock.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("CreateAd", ctx, stored(bike)).Return(domain.AdID(1), nil)
		m.On("CreateAd", ctx, stored(car)).Return(domain.AdID(0), boom)
		m.On("Rollback").Return(nil)

		_, err := usecase.NewImportAdsFunc(m)(ctx, usecase.ImportAdsRequest{OwnerID: ownerID, Ads: []usecase.ImportedAd{bike, car}})

		assert.ErrorIs(t, err, boom)
		m.AssertNotCalled(t, "Commit")
	})

	t.Run("a retry with the same key returns the first answer", func(t *testing.T) {
		m := mock.New(t)
		var hash string
		m.On("Begin", ctx).Return(nil)
		m.On("Rollback").Return(nil)
		m.On("Commit").Return(nil).Once()
		m.On("ClaimImport", ctx, key, testifymock.Anything).Run(func(args testifymock.Arguments) { hash = args.String(2) }).Return(true, nil).Once()
		m.On("CreateAd", ctx, stored(bike)).Return(domain.AdID(1), nil).Once()
		m.On("SaveImportedAds", ctx, key, []domain.AdID{1}).Return(nil).Once()
		req := usecase.ImportAdsRequest{OwnerID: ownerID, IdempotencyKey: "key-1", Ads: []usecase.ImportedAd{bike}}

		first, err := usecase.NewImportAdsFunc(m)(ctx, req)
		require.NoError(t, err)

		m.On("ClaimImport", ctx, key, hash).Return(false, nil)
		m.On("GetImport", ctx, key).Return(adsdao.Import{RequestHash: hash, AdIDs: first}, nil)
		second, err := usecase.NewImportAdsFunc(m)(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, first, second)

		req.Ads = []usecase.ImportedAd{car}
		m.On("ClaimImport", ctx, key, testifymock.Anything).Return(false, nil)
		_, err = usecase.NewImportAdsFunc(m)(ctx, req)
		assert.ErrorIs(t, err, usecase.ErrIdempotencyKeyReused)
	})

	invalid := []struct {
		name      string
		req       usecase.ImportAdsRequest
		wantField string
	}{
		{"faulty ad", usecase.ImportAdsRequest{OwnerID: ownerID, Ads: []usecase.ImportedAd{bike, {}}}, "ads[1].title"},
		{"too many ads", usecase.ImportAdsRequest{OwnerID: ownerID, Ads: make([]usecase.ImportedAd, 1001)}, "ads"},
		{"key too long", usecase.ImportAdsRequest{OwnerID: ownerID, IdempotencyKey: strings.Repeat("k", 256)}, "Idempotency-Key"},
		{"key with invalid bytes", usecase.ImportAdsRequest{OwnerID: ownerID, IdempotencyKey: "\xff"}, "Idempotency-Key"},
		{"malformed user id", usecase.ImportAdsRequest{OwnerID: "user-1"}, "Authorization"},
	}
	for _, tt := range invalid {
		t.Run("refuses "+tt.name, func(t *testing.T) {
			_, err := usecase.NewImportAdsFunc(mock.New(t))(ctx, tt.req)

			var got usecase.InvalidFieldError
			require.ErrorAs(t, err, &got)
			assert.Equal(t, tt.wantField, got.Field)
		})
	}
}
