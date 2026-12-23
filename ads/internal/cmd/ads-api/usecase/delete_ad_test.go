package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestDeleteAd(t *testing.T) {
	ctx := context.Background()
	req := usecase.DeleteAdRequest{AdID: 42, RequesterID: "user-1"}
	ownedAd := domain.Ad{ID: 42, UserID: "user-1"}

	t.Run("deletes the ad of the requester", func(t *testing.T) {
		m := mock.New(t)
		m.On("GetAdByID", ctx, domain.AdID(42)).Return(ownedAd, nil)
		m.On("DeleteAd", ctx, domain.AdID(42), domain.UserID("user-1")).Return(nil)

		require.NoError(t, usecase.NewDeleteAdFunc(m)(ctx, req))
	})

	t.Run("refuses to delete the ad of someone else", func(t *testing.T) {
		m := mock.New(t)
		m.On("GetAdByID", ctx, domain.AdID(42)).Return(domain.Ad{ID: 42, UserID: "user-2"}, nil)

		// The mock has no DeleteAd expectation: calling it would fail the test.
		assert.ErrorIs(t, usecase.NewDeleteAdFunc(m)(ctx, req), usecase.ErrNotOwner)
	})

	t.Run("fails when the ad does not exist", func(t *testing.T) {
		m := mock.New(t)
		m.On("GetAdByID", ctx, domain.AdID(42)).Return(domain.Ad{}, adsdao.ErrNotFound)

		assert.ErrorIs(t, usecase.NewDeleteAdFunc(m)(ctx, req), adsdao.ErrNotFound)
	})

	t.Run("fails when the ad is deleted concurrently", func(t *testing.T) {
		m := mock.New(t)
		m.On("GetAdByID", ctx, domain.AdID(42)).Return(ownedAd, nil)
		m.On("DeleteAd", ctx, domain.AdID(42), domain.UserID("user-1")).Return(adsdao.ErrNotFound)

		assert.ErrorIs(t, usecase.NewDeleteAdFunc(m)(ctx, req), adsdao.ErrNotFound)
	})

	t.Run("wraps dao errors", func(t *testing.T) {
		m := mock.New(t)
		dbErr := errors.New("connection reset")
		m.On("GetAdByID", ctx, domain.AdID(42)).Return(ownedAd, nil)
		m.On("DeleteAd", ctx, domain.AdID(42), domain.UserID("user-1")).Return(dbErr)

		assert.ErrorIs(t, usecase.NewDeleteAdFunc(m)(ctx, req), dbErr)
	})
}
