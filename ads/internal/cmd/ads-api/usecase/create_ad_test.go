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

// The DAO mock fails the test on any unexpected call: a test that does not expect Commit proves that nothing is committed.
func TestCreateAd(t *testing.T) {
	ctx := context.Background()
	owner := domain.UserID("user-1")

	ucReq := usecase.CreateAdRequest{
		Title:      "mountain bike",
		PriceCents: 15000,
		PhotoURL:   "https://example.com/bike.jpg",
		OwnerID:    owner,
	}
	daoReq := adsdao.CreateAdRequest{
		Title:      "mountain bike",
		PriceCents: 15000,
		PhotoURL:   "https://example.com/bike.jpg",
		OwnerID:    owner,
	}

	// newMock returns a DAO on which the user already has the given publications.
	newMock := func(t *testing.T, publications ...time.Duration) *mock.Mock {
		t.Helper()

		m := mock.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("LockPublications", ctx, owner).Return(nil)
		m.On("ListPublications", ctx, owner, 24*time.Hour).Return(publications, nil)
		m.On("Rollback").Return(nil)

		return m
	}

	t.Run("creates the fifth ad and records its publication", func(t *testing.T) {
		m := newMock(t, 1*time.Hour, 2*time.Hour, 3*time.Hour, 4*time.Hour)
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(7), nil)
		m.On("RecordPublication", ctx, owner, 24*time.Hour).Return(nil)
		m.On("Commit").Return(nil)

		got, err := usecase.NewCreateAdFunc(m)(ctx, ucReq)

		require.NoError(t, err)
		assert.Equal(t, domain.AdID(7), got)
	})

	t.Run("refuses an invalid ad without using the quota", func(t *testing.T) {
		_, err := usecase.NewCreateAdFunc(mock.New(t))(ctx, usecase.CreateAdRequest{OwnerID: owner})

		assert.ErrorIs(t, err, domain.ErrInvalidAd)
	})

	t.Run("refuses the sixth ad until the oldest publication expires", func(t *testing.T) {
		m := newMock(t, 1*time.Hour, 2*time.Hour, 3*time.Hour, 4*time.Hour, 5*time.Hour)

		_, err := usecase.NewCreateAdFunc(m)(ctx, ucReq)

		var quotaErr usecase.QuotaExceededError
		require.ErrorAs(t, err, &quotaErr)
		assert.Equal(t, time.Hour, quotaErr.RetryAfter)
	})

	t.Run("does not record a publication when the ad cannot be created", func(t *testing.T) {
		m := newMock(t)
		dbErr := errors.New("connection reset")
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(0), dbErr)

		_, err := usecase.NewCreateAdFunc(m)(ctx, ucReq)

		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("does not create the ad when the publication cannot be recorded", func(t *testing.T) {
		m := newMock(t)
		dbErr := errors.New("connection reset")
		m.On("CreateAd", ctx, daoReq).Return(domain.AdID(7), nil)
		m.On("RecordPublication", ctx, owner, 24*time.Hour).Return(dbErr)

		_, err := usecase.NewCreateAdFunc(m)(ctx, ucReq)

		assert.ErrorIs(t, err, dbErr)
	})
}
