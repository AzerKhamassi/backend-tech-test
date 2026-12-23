package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// ErrNotOwner is returned when a user acts on an ad that belongs to someone else.
var ErrNotOwner = errors.New("ad belongs to another user")

type (
	// DeleteAdFunc deletes an ad. It fails with dao.ErrNotFound when no ad matches the identifier, and with ErrNotOwner when the caller does not own the ad.
	DeleteAdFunc func(ctx context.Context, req DeleteAdRequest) error

	// DeleteAdRequest describes the ad to delete. CallerID is the authenticated user.
	DeleteAdRequest struct {
		ID       domain.AdID
		CallerID domain.UserID
	}

	deleteAd struct {
		adDAO adsdao.DAO
	}
)

// NewDeleteAdFunc returns a DeleteAdFunc backed by the given DAO.
func NewDeleteAdFunc(adDAO adsdao.DAO) DeleteAdFunc {
	return deleteAd{adDAO: adDAO}.deleteAd
}

func (uc deleteAd) deleteAd(ctx context.Context, req DeleteAdRequest) error {
	ad, err := uc.adDAO.GetAdByID(ctx, req.ID)
	if err != nil {
		return fmt.Errorf("unable to get ad %s: %w", req.ID, err)
	}

	// User IDs are UUIDs: upper and lower case are the same user.
	if !strings.EqualFold(ad.UserID.String(), req.CallerID.String()) {
		return fmt.Errorf("unable to delete ad %s: %w", req.ID, ErrNotOwner)
	}

	// No transaction needed: the owner of an ad never changes, and if the ad disappears in between, DeleteAd answers ErrNotFound.
	if err := uc.adDAO.DeleteAd(ctx, req.ID); err != nil {
		return fmt.Errorf("unable to delete ad %s: %w", req.ID, err)
	}

	return nil
}
