package postgres

import (
	"context"
	"fmt"
	"time"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// These queries use clock_timestamp() instead of now(): now() is the start of the transaction, which may have waited for the lock since.

// LockPublications makes the other transactions locking the same user wait for the end of this one.
func (d *DAO) LockPublications(ctx context.Context, ownerID domain.UserID) error {
	// Casting to uuid first gives the same lock whatever the letter case of the identifier.
	const query = `SELECT pg_advisory_xact_lock(hashtextextended('ad_publications:' || $1::uuid::text, 0))`

	if _, err := d.runner().ExecContext(ctx, query, string(ownerID)); err != nil {
		return fmt.Errorf("unable to lock publications: %w", err)
	}

	return nil
}

// ListPublications returns, for each publication of the user within the window, the time left before it leaves the window, shortest first.
func (d *DAO) ListPublications(ctx context.Context, ownerID domain.UserID, window time.Duration) ([]time.Duration, error) {
	const query = `
		SELECT EXTRACT(EPOCH FROM published_at + make_interval(secs => $2) - clock_timestamp())::float8
		FROM ad_publications
		WHERE user_id = $1::uuid AND published_at > clock_timestamp() - make_interval(secs => $2)
		ORDER BY published_at`

	rows, err := d.runner().QueryContext(ctx, query, string(ownerID), window.Seconds())
	if err != nil {
		return nil, fmt.Errorf("unable to list publications: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var publications []time.Duration
	for rows.Next() {
		var seconds float64
		if err := rows.Scan(&seconds); err != nil {
			return nil, fmt.Errorf("unable to scan publication: %w", err)
		}

		publications = append(publications, time.Duration(seconds*float64(time.Second)))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("unable to read publications: %w", err)
	}

	return publications, nil
}

// RecordPublication adds a publication for the user, and forgets the ones older than the window.
func (d *DAO) RecordPublication(ctx context.Context, ownerID domain.UserID, window time.Duration) error {
	const (
		purge  = `DELETE FROM ad_publications WHERE user_id = $1::uuid AND published_at <= clock_timestamp() - make_interval(secs => $2)`
		insert = `INSERT INTO ad_publications (user_id, published_at) VALUES ($1::uuid, clock_timestamp())`
	)

	if _, err := d.runner().ExecContext(ctx, purge, string(ownerID), window.Seconds()); err != nil {
		return fmt.Errorf("unable to purge publications: %w", err)
	}

	if _, err := d.runner().ExecContext(ctx, insert, string(ownerID)); err != nil {
		return fmt.Errorf("unable to record publication: %w", err)
	}

	return nil
}
