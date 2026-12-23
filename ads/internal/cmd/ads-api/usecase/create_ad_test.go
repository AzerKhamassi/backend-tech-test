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

const ownerID = domain.UserID("00000000-0000-0000-0000-000000000001")

func TestCreateAd(t *testing.T) {
	ctx := context.Background()

	ucReq := usecase.CreateAdRequest{
		Title:      "mountain bike",
		PriceCents: 15000,
		PhotoURL:   "https://example.com/bike.jpg",
		OwnerID:    ownerID,
	}
	daoReq := adsdao.CreateAdRequest{
		Title:      "mountain bike",
		PriceCents: 15000,
		PhotoURL:   "https://example.com/bike.jpg",
		OwnerID:    ownerID,
	}

	hours := func(ages ...int) []time.Duration {
		var durations []time.Duration
		for _, age := range ages {
			durations = append(durations, time.Duration(age)*time.Hour)
		}

		return durations
	}
	newMock := func(t *testing.T, ages []time.Duration) *mock.Mock {
		m := mock.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("LockPublications", ctx, ownerID).Return(nil)
		m.On("RecentPublicationAges", ctx, ownerID, 24*time.Hour).Return(ages, nil)
		m.On("Rollback").Return(nil)

		return m
	}

	t.Run("creates the ad and records its publication", func(t *testing.T) {
		m := newMock(t, hours(1, 2, 3, 4))
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(7), nil)
		m.On("RecordPublication", ctx, ownerID).Return(nil)
		m.On("Commit").Return(nil)

		got, err := usecase.NewCreateAdFunc(m)(ctx, ucReq)

		require.NoError(t, err)
		assert.Equal(t, domain.AdID(7), got)
	})

	t.Run("refuses a sixth ad and tells when to retry", func(t *testing.T) {
		m := newMock(t, hours(1, 2, 3, 4, 20))

		_, err := usecase.NewCreateAdFunc(m)(ctx, ucReq)

		var quota usecase.QuotaExceededError
		require.ErrorAs(t, err, &quota)
		assert.Equal(t, 4*time.Hour, quota.RetryAfter)
	})

	t.Run("error from dao", func(t *testing.T) {
		m := newMock(t, nil)
		dbErr := errors.New("connection reset")
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(0), dbErr)

		_, err := usecase.NewCreateAdFunc(m)(ctx, ucReq)

		assert.ErrorIs(t, err, dbErr)
		m.AssertNotCalled(t, "Commit")
	})
}
