package usecase

import (
	"context"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

// MaxPageSize is the maximum number of ads returned at once. It is also the default.
const MaxPageSize = 100

type (
	// ListAdsFunc returns a page of the ads matching the filters, newest first.
	ListAdsFunc func(ctx context.Context, req ListAdsRequest) (AdPage, error)

	// ListAdsRequest describes which ads to return.
	ListAdsRequest struct {
		OwnerID       domain.UserID
		MinPriceCents int64
		MaxPriceCents int64
		Title         string
		// Limit is the size of the page. MaxPageSize applies when it is 0 or too large.
		Limit int
		// After is the Next cursor of the previous page, or nil for the first page.
		After *domain.AdCursor
	}

	// AdPage is a page of ads. Next is nil on the last page.
	AdPage struct {
		Ads  []domain.Ad
		Next *domain.AdCursor
	}

	listAds struct {
		adDAO adsdao.DAO
	}
)

// NewListAdsFunc returns a new ListAdsFunc.
func NewListAdsFunc(adDAO adsdao.DAO) ListAdsFunc {
	return listAds{adDAO: adDAO}.listAds
}

func (uc listAds) listAds(ctx context.Context, req ListAdsRequest) (AdPage, error) {
	limit := req.Limit
	if limit <= 0 || limit > MaxPageSize {
		limit = MaxPageSize
	}

	ads, err := uc.adDAO.SearchAds(ctx, adsdao.SearchAdsRequest{
		OwnerID:       req.OwnerID,
		MinPriceCents: req.MinPriceCents,
		MaxPriceCents: req.MaxPriceCents,
		Title:         req.Title,
		After:         req.After,
		// One more than needed, to know whether there is a next page.
		Limit: limit + 1,
	})
	if err != nil {
		return AdPage{}, fmt.Errorf("unable to search ads: %w", err)
	}

	if len(ads) <= limit {
		return AdPage{Ads: ads}, nil
	}

	last := ads[limit-1]

	return AdPage{Ads: ads[:limit], Next: &domain.AdCursor{CreatedAt: last.CreatedAt, ID: last.ID}}, nil
}
