package usecase

import (
	"context"
	"errors"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// ErrNotOwner is returned when a user acts on an ad that belongs to someone else.
var ErrNotOwner = errors.New("ad belongs to another user")

type (
	// DeleteAdFunc permanently deletes an ad. It fails with dao.ErrNotFound when no ad matches the identifier, and with ErrNotOwner when the ad belongs to someone else.
	DeleteAdFunc func(ctx context.Context, req DeleteAdRequest) error

	// DeleteAdRequest describes the ad to delete. RequesterID is the authenticated user.
	DeleteAdRequest struct {
		AdID        domain.AdID
		RequesterID domain.UserID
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
	ad, err := uc.adDAO.GetAdByID(ctx, req.AdID)
	if err != nil {
		return fmt.Errorf("unable to get ad %s: %w", req.AdID, err)
	}

	if ad.UserID != req.RequesterID {
		return fmt.Errorf("unable to delete ad %s: %w", req.AdID, ErrNotOwner)
	}

	if err := uc.adDAO.DeleteAd(ctx, req.AdID, req.RequesterID); err != nil {
		return fmt.Errorf("unable to delete ad %s: %w", req.AdID, err)
	}

	return nil
}
