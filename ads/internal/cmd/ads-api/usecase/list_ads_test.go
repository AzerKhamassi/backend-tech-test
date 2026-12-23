package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestListAds(t *testing.T) {
	ctx := context.Background()

	t.Run("nominal", func(t *testing.T) {
		t.Run("returns all matching ads", func(t *testing.T) {
			m := mock.New(t)
			want := []domain.Ad{
				{ID: 1, Title: "bike", Price: 5000, UserID: "user-1"},
				{ID: 2, Title: "scooter", Price: 12000, UserID: "user-2"},
			}
			req := adsdao.SearchAdsRequest{Title: "bike"}
			m.On("SearchAds", ctx, req).Return(want, nil)

			got, err := usecase.NewListAdsFunc(m)(ctx, usecase.ListAdsRequest{Title: "bike"})

			require.NoError(t, err)
			assert.Equal(t, usecase.AdsPage{Ads: want}, got)
		})

		t.Run("returns empty slice when no ads match", func(t *testing.T) {
			m := mock.New(t)
			m.On("SearchAds", ctx, adsdao.SearchAdsRequest{Title: "ufo"}).Return(nil, nil)

			got, err := usecase.NewListAdsFunc(m)(ctx, usecase.ListAdsRequest{Title: "ufo"})

			require.NoError(t, err)
			assert.Empty(t, got.Ads)
		})

		t.Run("returns no ads for a malformed user id", func(t *testing.T) {
			got, err := usecase.NewListAdsFunc(mock.New(t))(ctx, usecase.ListAdsRequest{OwnerID: "user-1"})

			require.NoError(t, err)
			assert.Empty(t, got.Ads)
		})
	})

	t.Run("paging", func(t *testing.T) {
		now := time.Now()
		three := []domain.Ad{{ID: 3, CreatedAt: now}, {ID: 2, CreatedAt: now}, {ID: 1, CreatedAt: now}}

		tests := []struct {
			name  string
			limit int
			found []domain.Ad
			want  usecase.AdsPage
		}{
			{"more ads remain", 2, three, usecase.AdsPage{Ads: three[:2], Next: &domain.AdCursor{CreatedAt: now, ID: 2}}},
			{"last page is exactly full", 3, three, usecase.AdsPage{Ads: three}},
			{"last page is not full", 5, three, usecase.AdsPage{Ads: three}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				m := mock.New(t)
				after := &domain.AdCursor{CreatedAt: now, ID: 9}
				m.On("SearchAds", ctx, adsdao.SearchAdsRequest{After: after, Limit: tt.limit + 1}).Return(tt.found, nil)

				got, err := usecase.NewListAdsFunc(m)(ctx, usecase.ListAdsRequest{After: after, Limit: tt.limit})

				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			})
		}
	})

	t.Run("wraps DAO errors", func(t *testing.T) {
		m := mock.New(t)
		dbErr := errors.New("connection reset")
		m.On("SearchAds", ctx, adsdao.SearchAdsRequest{}).Return(nil, dbErr)

		_, err := usecase.NewListAdsFunc(m)(ctx, usecase.ListAdsRequest{})

		require.Error(t, err)
		assert.ErrorIs(t, err, dbErr)
	})
}
