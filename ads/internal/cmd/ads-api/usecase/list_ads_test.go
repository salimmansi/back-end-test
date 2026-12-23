package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestListAds(t *testing.T) {
	ctx := context.Background()
	createdAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	ads := []domain.Ad{
		{ID: 3, Title: "bike", CreatedAt: createdAt.Add(2 * time.Hour)},
		{ID: 2, Title: "bike", CreatedAt: createdAt.Add(time.Hour)},
		{ID: 1, Title: "bike", CreatedAt: createdAt},
	}

	t.Run("returns a page and the cursor of the next one", func(t *testing.T) {
		m := mock.New(t)
		m.On("SearchAds", ctx, adsdao.SearchAdsRequest{Title: "bike", Limit: 3}).Return(ads, nil)

		got, err := usecase.NewListAdsFunc(m)(ctx, usecase.ListAdsRequest{Title: "bike", Limit: 2})

		require.NoError(t, err)
		assert.Equal(t, usecase.AdPage{Ads: ads[:2], Next: &domain.AdCursor{CreatedAt: ads[1].CreatedAt, ID: 2}}, got)
	})

	t.Run("returns no cursor on the last page", func(t *testing.T) {
		m := mock.New(t)
		after := &domain.AdCursor{CreatedAt: createdAt.Add(3 * time.Hour), ID: 4}
		m.On("SearchAds", ctx, adsdao.SearchAdsRequest{After: after, Limit: 4}).Return(ads, nil)

		got, err := usecase.NewListAdsFunc(m)(ctx, usecase.ListAdsRequest{After: after, Limit: 3})

		require.NoError(t, err)
		assert.Equal(t, usecase.AdPage{Ads: ads}, got)
	})

	for name, limit := range map[string]int{"defaults to the maximum page size": 0, "caps the page size": 5000} {
		t.Run(name, func(t *testing.T) {
			m := mock.New(t)
			m.On("SearchAds", ctx, adsdao.SearchAdsRequest{Limit: 101}).Return(nil, nil)

			got, err := usecase.NewListAdsFunc(m)(ctx, usecase.ListAdsRequest{Limit: limit})

			require.NoError(t, err)
			assert.Empty(t, got)
		})
	}

	t.Run("wraps DAO errors", func(t *testing.T) {
		m := mock.New(t)
		dbErr := errors.New("connection reset")
		m.On("SearchAds", ctx, adsdao.SearchAdsRequest{Limit: 101}).Return(nil, dbErr)

		_, err := usecase.NewListAdsFunc(m)(ctx, usecase.ListAdsRequest{})

		assert.ErrorIs(t, err, dbErr)
	})
}
