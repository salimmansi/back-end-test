package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// MaxImportedAds is the maximum number of ads in a single import, which bounds the duration of its transaction.
const MaxImportedAds = 1000

var (
	// ErrTooManyAds is returned when an import exceeds MaxImportedAds.
	ErrTooManyAds = errors.New("too many ads in the import")
	// ErrIdempotencyKeyReused is returned when an idempotency key was already used to import different ads.
	ErrIdempotencyKeyReused = errors.New("idempotency key already used for a different import")
)

type (
	// ImportAdsFunc creates several ads at once: either all of them are created, or none.
	//
	// Importing the same ads again with the same idempotency key returns the ads created the first time.
	ImportAdsFunc func(ctx context.Context, req ImportAdsRequest) ([]domain.AdID, error)

	// ImportAdsRequest describes the ads to import. OwnerID is the authenticated user. IdempotencyKey is optional.
	ImportAdsRequest struct {
		OwnerID        domain.UserID
		IdempotencyKey string
		Ads            []ImportedAd
	}

	// ImportedAd is a single ad of an import.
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
	if len(req.Ads) == 0 {
		return nil, nil
	}

	if len(req.Ads) > MaxImportedAds {
		return nil, fmt.Errorf("unable to import %d ads: %w", len(req.Ads), ErrTooManyAds)
	}

	for i, ad := range req.Ads {
		if err := domain.ValidateAd(ad.Title, ad.PriceCents, ad.PhotoURL); err != nil {
			return nil, fmt.Errorf("ad at index %d: %w", i, err)
		}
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

		previous, err := tx.StartImport(ctx, key, hash)
		if err != nil {
			return nil, fmt.Errorf("unable to start import: %w", err)
		}

		if previous != nil {
			if previous.RequestHash != hash {
				return nil, ErrIdempotencyKeyReused
			}

			return previous.AdIDs, nil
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
			return nil, fmt.Errorf("unable to import ad at index %d: %w", i, err)
		}

		ids = append(ids, id)
	}

	if req.IdempotencyKey != "" {
		if err := tx.FinishImport(ctx, key, ids); err != nil {
			return nil, fmt.Errorf("unable to finish import: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("unable to import ads: %w", err)
	}

	return ids, nil
}

func hashAds(ads []ImportedAd) (string, error) {
	raw, err := json.Marshal(ads)
	if err != nil {
		return "", fmt.Errorf("unable to hash ads: %w", err)
	}

	sum := sha256.Sum256(raw)

	return hex.EncodeToString(sum[:]), nil
}
