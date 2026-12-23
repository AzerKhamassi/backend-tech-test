package dao

import (
	"context"
	"time"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// Store reads and writes ads. It is implemented both by the DAO, where every call is its own transaction, and by a Tx opened from it.
type Store interface {
	// CreateAd inserts an ad and returns its generated identifier.
	CreateAd(ctx context.Context, req CreateAdRequest) (domain.AdID, error)
	// GetAdByID returns a single ad, or ErrNotFound.
	GetAdByID(ctx context.Context, id domain.AdID) (domain.Ad, error)
	// DeleteAd removes an ad, or returns ErrNotFound.
	DeleteAd(ctx context.Context, id domain.AdID) error
	// SearchAds returns the ads matching the filters, newest first.
	SearchAds(ctx context.Context, req SearchAdsRequest) ([]domain.Ad, error)
}

// DAO stores and retrieves ads.
type DAO interface {
	Store
	// Begin opens a transaction. Every call made on the returned Tx is part of it, and the caller must end it with Commit or Rollback.
	Begin(ctx context.Context) (Tx, error)
}

// Tx is a Store scoped to an opened transaction.
type Tx interface {
	Store
	// ClaimImport records the import and returns true, or returns false when the same key was already used.
	ClaimImport(ctx context.Context, key ImportKey, requestHash string) (bool, error)
	// GetImport returns an import already claimed.
	GetImport(ctx context.Context, key ImportKey) (Import, error)
	// SaveImportedAds stores the ads created by a claimed import.
	SaveImportedAds(ctx context.Context, key ImportKey, ids []domain.AdID) error
	// LockPublications makes the other transactions publishing for the same user wait until this one ends.
	LockPublications(ctx context.Context, userID domain.UserID) error
	// RecentPublicationAges returns how long ago the user published each ad of the given window, most recent first.
	RecentPublicationAges(ctx context.Context, userID domain.UserID, window time.Duration) ([]time.Duration, error)
	// RecordPublication remembers that the user just published an ad.
	RecordPublication(ctx context.Context, userID domain.UserID) error
	// Commit applies every change made through the transaction.
	Commit() error
	// Rollback discards every change made through the transaction. Calling it on an already committed transaction does nothing, so `defer func() { _ = tx.Rollback() }()` is a safe guard.
	Rollback() error
}

// SearchAdsRequest describes an ad search. Zero values mean "no filter on this field".
type SearchAdsRequest struct {
	OwnerID       domain.UserID
	MinPriceCents int64
	MaxPriceCents int64
	Title         string
	// After only keeps the ads that come after this position.
	After *domain.AdCursor
	Limit int
}

// CreateAdRequest carries the data needed to create an ad.
type CreateAdRequest struct {
	Title      string
	PriceCents int64
	PhotoURL   string
	OwnerID    domain.UserID
}

// ImportKey identifies a bulk import. Two users can use the same idempotency key.
type ImportKey struct {
	OwnerID        domain.UserID
	IdempotencyKey string
}

// Import is a bulk import already done.
type Import struct {
	// RequestHash identifies the content of the import.
	RequestHash string
	AdIDs       []domain.AdID
}

const (
	// ErrNotFound is returned when no ad matches the requested identifier.
	ErrNotFound sentinelError = "ad not found"
	// ErrUnknownOwner is returned when an ad references a user that does not exist.
	ErrUnknownOwner sentinelError = "unknown owner"
)

type sentinelError string

// Error implements the error interface.
func (e sentinelError) Error() string { return string(e) }
