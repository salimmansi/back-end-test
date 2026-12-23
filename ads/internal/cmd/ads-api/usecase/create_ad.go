package usecase

import (
	"context"
	"fmt"
	"time"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

const (
	// MaxPublications is the number of ads a user can create within PublicationWindow. Imported ads do not count.
	MaxPublications = 5
	// PublicationWindow is the rolling period MaxPublications applies to.
	PublicationWindow = 24 * time.Hour
)

type (
	// CreateAdFunc creates an ad owned by the calling user. It fails with domain.ErrInvalidAd when the content of the ad is not acceptable, and with a QuotaExceededError when the user published too many ads recently.
	CreateAdFunc func(ctx context.Context, req CreateAdRequest) (domain.AdID, error)

	// CreateAdRequest describes the ad to create. OwnerID is the authenticated user: a caller can never create an ad on behalf of someone else.
	CreateAdRequest struct {
		Title      string
		PriceCents int64
		PhotoURL   string
		OwnerID    domain.UserID
	}

	// QuotaExceededError is returned when a user reached MaxPublications.
	QuotaExceededError struct {
		// RetryAfter is the time left before the user can publish again.
		RetryAfter time.Duration
	}

	createAd struct {
		adDAO adsdao.DAO
	}
)

// Error implements the error interface.
func (e QuotaExceededError) Error() string {
	return fmt.Sprintf("publication quota exceeded, retry in %s", e.RetryAfter)
}

// NewCreateAdFunc returns a CreateAdFunc backed by the given DAO.
func NewCreateAdFunc(adDAO adsdao.DAO) CreateAdFunc {
	return createAd{adDAO: adDAO}.createAd
}

func (uc createAd) createAd(ctx context.Context, req CreateAdRequest) (domain.AdID, error) {
	if err := domain.ValidateAd(req.Title, req.PriceCents, req.PhotoURL); err != nil {
		return 0, err
	}

	tx, err := uc.adDAO.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// Without this lock, simultaneous requests would all see the last slot as free.
	if err := tx.LockPublications(ctx, req.OwnerID); err != nil {
		return 0, fmt.Errorf("unable to check quota: %w", err)
	}

	publications, err := tx.ListPublications(ctx, req.OwnerID, PublicationWindow)
	if err != nil {
		return 0, fmt.Errorf("unable to check quota: %w", err)
	}

	if excess := len(publications) - MaxPublications; excess >= 0 {
		return 0, QuotaExceededError{RetryAfter: publications[excess]}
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

	if err := tx.RecordPublication(ctx, req.OwnerID, PublicationWindow); err != nil {
		return 0, fmt.Errorf("unable to record publication: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("unable to create ad: %w", err)
	}

	return adID, nil
}
