package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// StartImport records an import, or returns the one already recorded under the same key.
func (d *DAO) StartImport(ctx context.Context, key adsdao.ImportKey, requestHash string) (*adsdao.Import, error) {
	// When the same key is being inserted by another transaction, this statement waits for it to end.
	const insert = `
		INSERT INTO ad_imports (user_id, idempotency_key, request_hash)
		VALUES ($1::uuid, $2, $3)
		ON CONFLICT DO NOTHING`

	result, err := d.runner().ExecContext(ctx, insert, string(key.OwnerID), key.IdempotencyKey, requestHash)
	if err != nil {
		return nil, fmt.Errorf("unable to record import: %w", err)
	}

	inserted, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("unable to count recorded imports: %w", err)
	}

	if inserted == 1 {
		return nil, nil
	}

	const query = `SELECT request_hash, ad_ids FROM ad_imports WHERE user_id = $1::uuid AND idempotency_key = $2`

	var (
		previous adsdao.Import
		rawIDs   []byte
	)
	if err := d.runner().QueryRowContext(ctx, query, string(key.OwnerID), key.IdempotencyKey).Scan(&previous.RequestHash, &rawIDs); err != nil {
		return nil, fmt.Errorf("unable to get previous import: %w", err)
	}

	if err := json.Unmarshal(rawIDs, &previous.AdIDs); err != nil {
		return nil, fmt.Errorf("unable to decode previous import: %w", err)
	}

	return &previous, nil
}

// FinishImport saves the ads created by an import recorded with StartImport.
func (d *DAO) FinishImport(ctx context.Context, key adsdao.ImportKey, adIDs []domain.AdID) error {
	const query = `UPDATE ad_imports SET ad_ids = $3::jsonb WHERE user_id = $1::uuid AND idempotency_key = $2`

	rawIDs, err := json.Marshal(adIDs)
	if err != nil {
		return fmt.Errorf("unable to encode imported ads: %w", err)
	}

	if _, err := d.runner().ExecContext(ctx, query, string(key.OwnerID), key.IdempotencyKey, string(rawIDs)); err != nil {
		return fmt.Errorf("unable to save import result: %w", err)
	}

	return nil
}
