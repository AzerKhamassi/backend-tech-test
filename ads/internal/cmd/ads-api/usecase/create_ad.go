package usecase

import (
	"context"
	"fmt"
	"time"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

const (
	maxPublications   = 5
	publicationWindow = 24 * time.Hour
)

// QuotaExceededError is returned when a user published too many ads recently.
type QuotaExceededError struct {
	// RetryAfter is the time left before the user can publish again.
	RetryAfter time.Duration
}

// Error implements the error interface.
func (e QuotaExceededError) Error() string {
	return fmt.Sprintf("publishing quota exceeded, retry in %s", e.RetryAfter)
}

type (
	// CreateAdFunc creates an ad owned by the calling user, who can publish at most 5 of them per rolling 24 hours. It fails with an InvalidFieldError when the request is refused, and with a QuotaExceededError when the quota is reached.
	CreateAdFunc func(ctx context.Context, req CreateAdRequest) (domain.AdID, error)

	// CreateAdRequest describes the ad to create. OwnerID is the authenticated user: a caller can never create an ad on behalf of someone else.
	CreateAdRequest struct {
		Title      string
		PriceCents int64
		PhotoURL   string
		OwnerID    domain.UserID
	}

	createAd struct {
		adDAO adsdao.DAO
	}
)

// NewCreateAdFunc returns a CreateAdFunc backed by the given DAO.
func NewCreateAdFunc(adDAO adsdao.DAO) CreateAdFunc {
	return createAd{adDAO: adDAO}.createAd
}

func (uc createAd) createAd(ctx context.Context, req CreateAdRequest) (domain.AdID, error) {
	if err := validateOwner(req.OwnerID); err != nil {
		return 0, err
	}

	if err := validateAd("", req.Title, req.PriceCents, req.PhotoURL); err != nil {
		return 0, err
	}

	tx, err := uc.adDAO.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := checkQuota(ctx, tx, req.OwnerID); err != nil {
		return 0, err
	}

	adID, err := tx.CreateAd(ctx, adsdao.CreateAdRequest{
		Title:      req.Title,
		PriceCents: req.PriceCents,
		PhotoURL:   req.PhotoURL,
		OwnerID:    req.OwnerID,
	})
	if err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}

	if err := tx.RecordPublication(ctx, req.OwnerID); err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}

	return adID, nil
}

// checkQuota must run in the transaction creating the ad: the lock it takes prevents simultaneous requests from all seeing the last free slot.
func checkQuota(ctx context.Context, tx adsdao.Tx, userID domain.UserID) error {
	if err := tx.LockPublications(ctx, userID); err != nil {
		return fmt.Errorf("unable to check quota: %w", err)
	}

	ages, err := tx.RecentPublicationAges(ctx, userID, publicationWindow)
	if err != nil {
		return fmt.Errorf("unable to check quota: %w", err)
	}

	if len(ages) >= maxPublications {
		// A slot opens when the 5th most recent publication leaves the window.
		return QuotaExceededError{RetryAfter: publicationWindow - ages[maxPublications-1]}
	}

	return nil
}
