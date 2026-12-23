package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestDeleteAd(t *testing.T) {
	ctx := context.Background()
	ad := domain.Ad{ID: 42, UserID: "user-1"}

	t.Run("the owner deletes the ad", func(t *testing.T) {
		m := mock.New(t)
		m.On("GetAdByID", ctx, domain.AdID(42)).Return(ad, nil)
		m.On("DeleteAd", ctx, domain.AdID(42)).Return(nil)

		require.NoError(t, usecase.NewDeleteAdFunc(m)(ctx, usecase.DeleteAdRequest{ID: 42, CallerID: "user-1"}))
	})

	t.Run("another user cannot delete it", func(t *testing.T) {
		m := mock.New(t)
		m.On("GetAdByID", ctx, domain.AdID(42)).Return(ad, nil)

		err := usecase.NewDeleteAdFunc(m)(ctx, usecase.DeleteAdRequest{ID: 42, CallerID: "user-2"})

		assert.ErrorIs(t, err, usecase.ErrNotOwner)
		m.AssertNotCalled(t, "DeleteAd")
	})

	t.Run("unknown ad", func(t *testing.T) {
		m := mock.New(t)
		m.On("GetAdByID", ctx, domain.AdID(42)).Return(domain.Ad{}, adsdao.ErrNotFound)

		err := usecase.NewDeleteAdFunc(m)(ctx, usecase.DeleteAdRequest{ID: 42, CallerID: "user-1"})

		assert.ErrorIs(t, err, adsdao.ErrNotFound)
	})

	t.Run("error from dao", func(t *testing.T) {
		m := mock.New(t)
		dbErr := errors.New("connection reset")
		m.On("GetAdByID", ctx, domain.AdID(42)).Return(ad, nil)
		m.On("DeleteAd", ctx, domain.AdID(42)).Return(dbErr)

		err := usecase.NewDeleteAdFunc(m)(ctx, usecase.DeleteAdRequest{ID: 42, CallerID: "user-1"})

		assert.ErrorIs(t, err, dbErr)
	})
}
