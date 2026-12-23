package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	testifymock "github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

// The DAO mock fails the test on any unexpected call: a test that does not expect Commit proves that nothing is committed.
func TestImportAds(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("connection reset")
	bike := adsdao.CreateAdRequest{Title: "bike", PriceCents: 5000, PhotoURL: "https://example.com/1.jpg", OwnerID: "user-1"}
	car := adsdao.CreateAdRequest{Title: "car", PriceCents: 200000, PhotoURL: "https://example.com/2.jpg", OwnerID: "user-1"}
	req := usecase.ImportAdsRequest{OwnerID: "user-1", Ads: []usecase.ImportedAd{
		{Title: "bike", PriceCents: 5000, PhotoURL: "https://example.com/1.jpg"},
		{Title: "car", PriceCents: 200000, PhotoURL: "https://example.com/2.jpg"},
	}}
	keyed := req
	keyed.IdempotencyKey = "key-1"
	key := adsdao.ImportKey{OwnerID: "user-1", IdempotencyKey: "key-1"}

	t.Run("creates every ad in one transaction", func(t *testing.T) {
		m := mock.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("CreateAd", ctx, bike).Return(domain.AdID(1), nil)
		m.On("CreateAd", ctx, car).Return(domain.AdID(2), nil)
		m.On("Commit").Return(nil)
		m.On("Rollback").Return(nil)

		got, err := usecase.NewImportAdsFunc(m)(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, []domain.AdID{1, 2}, got)
	})

	t.Run("rolls back when an ad cannot be created", func(t *testing.T) {
		m := mock.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("CreateAd", ctx, bike).Return(domain.AdID(1), nil)
		m.On("CreateAd", ctx, car).Return(domain.AdID(0), boom)
		m.On("Rollback").Return(nil)

		got, err := usecase.NewImportAdsFunc(m)(ctx, req)

		require.ErrorIs(t, err, boom)
		assert.Nil(t, got)
	})

	t.Run("fails when the transaction cannot be committed", func(t *testing.T) {
		m := mock.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("CreateAd", ctx, testifymock.Anything).Return(domain.AdID(1), nil)
		m.On("Commit").Return(boom)
		m.On("Rollback").Return(nil)

		_, err := usecase.NewImportAdsFunc(m)(ctx, req)

		require.ErrorIs(t, err, boom)
	})

	t.Run("does nothing without ads", func(t *testing.T) {
		got, err := usecase.NewImportAdsFunc(mock.New(t))(ctx, usecase.ImportAdsRequest{OwnerID: "user-1"})

		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("imports nothing when one of the ads is invalid", func(t *testing.T) {
		invalid := usecase.ImportAdsRequest{OwnerID: "user-1", Ads: []usecase.ImportedAd{req.Ads[0], {Title: ""}}}

		_, err := usecase.NewImportAdsFunc(mock.New(t))(ctx, invalid)

		require.ErrorIs(t, err, domain.ErrInvalidAd)
		assert.ErrorContains(t, err, "index 1")
	})

	t.Run("refuses too many ads", func(t *testing.T) {
		tooMany := usecase.ImportAdsRequest{Ads: make([]usecase.ImportedAd, usecase.MaxImportedAds+1)}

		_, err := usecase.NewImportAdsFunc(mock.New(t))(ctx, tooMany)

		require.ErrorIs(t, err, usecase.ErrTooManyAds)
	})

	t.Run("records the import, then replays it for the same key", func(t *testing.T) {
		var hash string
		m := mock.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("StartImport", ctx, key, testifymock.AnythingOfType("string")).
			Run(func(args testifymock.Arguments) { hash = args.String(2) }).
			Return(nil, nil)
		m.On("CreateAd", ctx, bike).Return(domain.AdID(1), nil)
		m.On("CreateAd", ctx, car).Return(domain.AdID(2), nil)
		m.On("FinishImport", ctx, key, []domain.AdID{1, 2}).Return(nil)
		m.On("Commit").Return(nil)
		m.On("Rollback").Return(nil)

		first, err := usecase.NewImportAdsFunc(m)(ctx, keyed)
		require.NoError(t, err)

		retry := mock.New(t)
		retry.On("Begin", ctx).Return(nil)
		retry.On("StartImport", ctx, key, hash).Return(&adsdao.Import{RequestHash: hash, AdIDs: first}, nil)
		retry.On("Rollback").Return(nil)

		second, err := usecase.NewImportAdsFunc(retry)(ctx, keyed)

		require.NoError(t, err)
		assert.Equal(t, first, second)
	})

	t.Run("refuses a key already used for other ads", func(t *testing.T) {
		m := mock.New(t)
		m.On("Begin", ctx).Return(nil)
		m.On("StartImport", ctx, key, testifymock.Anything).Return(&adsdao.Import{RequestHash: "other"}, nil)
		m.On("Rollback").Return(nil)

		_, err := usecase.NewImportAdsFunc(m)(ctx, keyed)

		require.ErrorIs(t, err, usecase.ErrIdempotencyKeyReused)
	})
}
