package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// ClaimImport records the import and returns true, or returns false when the same key was already used. While another transaction holds the same key, PostgreSQL makes this one wait for its outcome.
func (d *DAO) ClaimImport(ctx context.Context, key adsdao.ImportKey, requestHash string) (bool, error) {
	const query = `
		INSERT INTO ad_imports (user_id, idempotency_key, request_hash)
		VALUES ($1::uuid, $2, $3)
		ON CONFLICT DO NOTHING`

	result, err := d.runner().ExecContext(ctx, query, string(key.OwnerID), key.IdempotencyKey, requestHash)
	if err != nil {
		return false, fmt.Errorf("unable to claim import: %w", err)
	}

	inserted, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("unable to count claimed imports: %w", err)
	}

	return inserted == 1, nil
}

// GetImport returns an import already claimed.
func (d *DAO) GetImport(ctx context.Context, key adsdao.ImportKey) (adsdao.Import, error) {
	const query = `SELECT request_hash, ad_ids::text FROM ad_imports WHERE user_id = $1::uuid AND idempotency_key = $2`

	var (
		found  adsdao.Import
		rawIDs string
	)
	if err := d.runner().QueryRowContext(ctx, query, string(key.OwnerID), key.IdempotencyKey).Scan(&found.RequestHash, &rawIDs); err != nil {
		return adsdao.Import{}, fmt.Errorf("unable to get import: %w", err)
	}

	if err := json.Unmarshal([]byte(rawIDs), &found.AdIDs); err != nil {
		return adsdao.Import{}, fmt.Errorf("unable to read imported ads: %w", err)
	}

	return found, nil
}

// SaveImportedAds stores the ads created by a claimed import.
func (d *DAO) SaveImportedAds(ctx context.Context, key adsdao.ImportKey, ids []domain.AdID) error {
	const query = `UPDATE ad_imports SET ad_ids = $3::jsonb WHERE user_id = $1::uuid AND idempotency_key = $2`

	rawIDs, err := json.Marshal(ids)
	if err != nil {
		return fmt.Errorf("unable to encode imported ads: %w", err)
	}

	if _, err := d.runner().ExecContext(ctx, query, string(key.OwnerID), key.IdempotencyKey, string(rawIDs)); err != nil {
		return fmt.Errorf("unable to save imported ads: %w", err)
	}

	return nil
}
