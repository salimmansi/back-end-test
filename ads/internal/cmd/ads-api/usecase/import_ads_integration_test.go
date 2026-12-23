package usecase_test

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/postgres"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

// newIntegrationDAO connects to the migrated database at TEST_DATABASE_URL, or skips the test when it is not set.
func newIntegrationDAO(t *testing.T) *postgres.DAO {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	dao, err := postgres.New(context.Background(), dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = dao.Close() })

	return dao
}

// newUserID returns a random user, so that tests never see the ads of one another.
func newUserID() domain.UserID {
	var b [16]byte
	_, _ = rand.Read(b[:])

	return domain.UserID(fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]))
}

func TestImportAdsIntegration(t *testing.T) {
	ctx := context.Background()
	dao := newIntegrationDAO(t)
	importAds := usecase.NewImportAdsFunc(dao)

	countAds := func(t *testing.T, owner domain.UserID) int {
		t.Helper()

		ads, err := dao.SearchAds(ctx, adsdao.SearchAdsRequest{OwnerID: owner, Limit: 100})
		require.NoError(t, err)

		return len(ads)
	}

	const photo = "https://example.com/photo.jpg"

	valid := []usecase.ImportedAd{{Title: "bike", PriceCents: 5000, PhotoURL: photo}, {Title: "car", PriceCents: 200000, PhotoURL: photo}}
	// PostgreSQL refuses a text that is not valid UTF-8: the second ad fails after the first one was inserted.
	failing := []usecase.ImportedAd{valid[0], {Title: "\xff", PhotoURL: photo}}

	t.Run("a failed import leaves nothing behind and can be retried", func(t *testing.T) {
		owner := newUserID()

		_, err := importAds(ctx, usecase.ImportAdsRequest{OwnerID: owner, IdempotencyKey: "k", Ads: failing})
		require.Error(t, err)
		assert.Zero(t, countAds(t, owner))

		ids, err := importAds(ctx, usecase.ImportAdsRequest{OwnerID: owner, IdempotencyKey: "k", Ads: valid})
		require.NoError(t, err)
		assert.Len(t, ids, 2)
		assert.Equal(t, 2, countAds(t, owner))
	})

	t.Run("concurrent imports with the same key create the ads once", func(t *testing.T) {
		const attempts = 8

		owner := newUserID()
		ids, errs := make([][]domain.AdID, attempts), make([]error, attempts)

		var wg sync.WaitGroup
		for i := range attempts {
			wg.Go(func() {
				ids[i], errs[i] = importAds(ctx, usecase.ImportAdsRequest{OwnerID: owner, IdempotencyKey: "k", Ads: valid})
			})
		}
		wg.Wait()

		for i := range attempts {
			require.NoError(t, errs[i])
			assert.Equal(t, ids[0], ids[i])
		}
		assert.Equal(t, 2, countAds(t, owner))
	})

	t.Run("the same key can be used by two users", func(t *testing.T) {
		first, second := newUserID(), newUserID()

		for _, owner := range []domain.UserID{first, second} {
			_, err := importAds(ctx, usecase.ImportAdsRequest{OwnerID: owner, IdempotencyKey: "k", Ads: valid})
			require.NoError(t, err)
		}

		assert.Equal(t, 2, countAds(t, first))
		assert.Equal(t, 2, countAds(t, second))
	})
}
