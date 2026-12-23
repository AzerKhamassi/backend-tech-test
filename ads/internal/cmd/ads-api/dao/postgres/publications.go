package postgres

import (
	"context"
	"fmt"
	"time"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// LockPublications makes the other transactions publishing for the same user wait until this one ends. The other users are not affected.
func (d *DAO) LockPublications(ctx context.Context, userID domain.UserID) error {
	// Going through uuid gives the same lock whatever the letter case of the identifier.
	const query = `SELECT pg_advisory_xact_lock(hashtextextended($1::uuid::text, 0))`

	if _, err := d.runner().ExecContext(ctx, query, string(userID)); err != nil {
		return fmt.Errorf("unable to lock publications: %w", err)
	}

	return nil
}

// RecentPublicationAges returns how long ago the user published each ad of the given window, most recent first.
func (d *DAO) RecentPublicationAges(ctx context.Context, userID domain.UserID, window time.Duration) ([]time.Duration, error) {
	// clock_timestamp is the actual time, whereas now() is when the transaction started, before it waited for the lock.
	const query = `
		SELECT extract(epoch FROM clock_timestamp() - published_at)::float8
		FROM ad_publications
		WHERE user_id = $1::uuid AND published_at > clock_timestamp() - make_interval(secs => $2)
		ORDER BY published_at DESC`

	rows, err := d.runner().QueryContext(ctx, query, string(userID), window.Seconds())
	if err != nil {
		return nil, fmt.Errorf("unable to get publications: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var ages []time.Duration
	for rows.Next() {
		var seconds float64
		if err := rows.Scan(&seconds); err != nil {
			return nil, fmt.Errorf("unable to scan publication: %w", err)
		}

		ages = append(ages, time.Duration(seconds*float64(time.Second)))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("unable to read publications: %w", err)
	}

	return ages, nil
}

// RecordPublication remembers that the user just published an ad.
func (d *DAO) RecordPublication(ctx context.Context, userID domain.UserID) error {
	if _, err := d.runner().ExecContext(ctx, `INSERT INTO ad_publications (user_id) VALUES ($1::uuid)`, string(userID)); err != nil {
		return fmt.Errorf("unable to record publication: %w", err)
	}

	return nil
}
