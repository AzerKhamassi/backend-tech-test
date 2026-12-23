package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

const (
	maxImportedAds          = 1000
	maxIdempotencyKeyLength = 255
)

// ErrIdempotencyKeyReused is returned when a key already used for an import comes back with different ads.
var ErrIdempotencyKeyReused = errors.New("idempotency key already used for a different import")

type (
	// ImportAdsFunc creates every ad, or none of them when anything fails. It returns the identifiers in the order of the request.
	ImportAdsFunc func(ctx context.Context, req ImportAdsRequest) ([]domain.AdID, error)

	// ImportAdsRequest describes a bulk import. When IdempotencyKey is set, sending the same import again returns the ads created the first time.
	ImportAdsRequest struct {
		OwnerID        domain.UserID
		IdempotencyKey string
		Ads            []ImportedAd
	}

	// ImportedAd is one ad of a bulk import.
	ImportedAd struct {
		Title      string
		PriceCents int64
		PhotoURL   string
	}

	importAds struct {
		adDAO adsdao.DAO
	}
)

// NewImportAdsFunc returns an ImportAdsFunc backed by the given DAO.
func NewImportAdsFunc(adDAO adsdao.DAO) ImportAdsFunc {
	return importAds{adDAO: adDAO}.importAds
}

func (uc importAds) importAds(ctx context.Context, req ImportAdsRequest) ([]domain.AdID, error) {
	if err := validateImport(req); err != nil {
		return nil, err
	}

	tx, err := uc.adDAO.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to import ads: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	key := adsdao.ImportKey{OwnerID: req.OwnerID, IdempotencyKey: req.IdempotencyKey}

	if req.IdempotencyKey != "" {
		hash, err := hashAds(req.Ads)
		if err != nil {
			return nil, err
		}

		claimed, err := tx.ClaimImport(ctx, key, hash)
		if err != nil {
			return nil, fmt.Errorf("unable to import ads: %w", err)
		}

		if !claimed {
			return previousImport(ctx, tx, key, hash)
		}
	}

	ids := make([]domain.AdID, 0, len(req.Ads))

	for i, ad := range req.Ads {
		id, err := tx.CreateAd(ctx, adsdao.CreateAdRequest{
			Title:      ad.Title,
			PriceCents: ad.PriceCents,
			PhotoURL:   ad.PhotoURL,
			OwnerID:    req.OwnerID,
		})
		if err != nil {
			return nil, fmt.Errorf("unable to import ad %d: %w", i, err)
		}

		ids = append(ids, id)
	}

	if req.IdempotencyKey != "" {
		if err := tx.SaveImportedAds(ctx, key, ids); err != nil {
			return nil, fmt.Errorf("unable to import ads: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("unable to import ads: %w", err)
	}

	return ids, nil
}

func previousImport(ctx context.Context, tx adsdao.Tx, key adsdao.ImportKey, hash string) ([]domain.AdID, error) {
	previous, err := tx.GetImport(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("unable to get previous import: %w", err)
	}

	if previous.RequestHash != hash {
		return nil, ErrIdempotencyKeyReused
	}

	return previous.AdIDs, nil
}

func validateImport(req ImportAdsRequest) error {
	if err := validateOwner(req.OwnerID); err != nil {
		return err
	}

	if len(req.IdempotencyKey) > maxIdempotencyKeyLength || strings.ContainsFunc(req.IdempotencyKey, isNotPrintableASCII) {
		return InvalidFieldError{Field: "Idempotency-Key", Message: "must have at most 255 printable ASCII characters"}
	}

	if len(req.Ads) > maxImportedAds {
		return InvalidFieldError{Field: "ads", Message: "must have at most 1000 ads"}
	}

	for i, ad := range req.Ads {
		if err := validateAd(fmt.Sprintf("ads[%d].", i), ad.Title, ad.PriceCents, ad.PhotoURL); err != nil {
			return err
		}
	}

	return nil
}

func isNotPrintableASCII(r rune) bool {
	return r > unicode.MaxASCII || !unicode.IsPrint(r)
}

// hashAds identifies the content of an import, to recognise a key reused by mistake.
func hashAds(ads []ImportedAd) (string, error) {
	encoded, err := json.Marshal(ads)
	if err != nil {
		return "", fmt.Errorf("unable to hash import: %w", err)
	}

	return fmt.Sprintf("%x", sha256.Sum256(encoded)), nil
}
