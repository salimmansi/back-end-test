package usecase_test

import (
	"context"
	"database/sql"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestCreateAdIntegration(t *testing.T) {
	ctx := context.Background()
	dao := newIntegrationDAO(t)
	createAd := usecase.NewCreateAdFunc(dao)

	// publish creates count ads at the same time and returns the created ones. Any error other than the quota fails the test.
	publish := func(t *testing.T, owner domain.UserID, count int) []domain.AdID {
		t.Helper()

		ids, errs := make([]domain.AdID, count), make([]error, count)

		var wg sync.WaitGroup
		for i := range count {
			wg.Go(func() {
				ids[i], errs[i] = createAd(ctx, usecase.CreateAdRequest{Title: "bike", PriceCents: 5000, PhotoURL: "https://example.com/bike.jpg", OwnerID: owner})
			})
		}
		wg.Wait()

		var created []domain.AdID
		for i, err := range errs {
			if err == nil {
				created = append(created, ids[i])
				continue
			}

			var quotaErr usecase.QuotaExceededError
			require.ErrorAs(t, err, &quotaErr)
			assert.InDelta(t, 24*time.Hour, quotaErr.RetryAfter, float64(time.Minute))
		}

		return created
	}

	t.Run("simultaneous requests cannot exceed the quota", func(t *testing.T) {
		assert.Len(t, publish(t, newUserID(), 20), usecase.MaxPublications)
	})

	t.Run("each user has their own quota", func(t *testing.T) {
		assert.Len(t, publish(t, newUserID(), 5), 5)
		assert.Len(t, publish(t, newUserID(), 5), 5)
	})

	t.Run("deleting an ad does not give its slot back", func(t *testing.T) {
		owner := newUserID()
		ids := publish(t, owner, 5)
		require.Len(t, ids, 5)
		require.NoError(t, dao.DeleteAd(ctx, ids[0], owner))

		assert.Empty(t, publish(t, owner, 1))
	})

	t.Run("imports ignore the quota and do not use it", func(t *testing.T) {
		owner := newUserID()
		importAds := usecase.NewImportAdsFunc(dao)
		req := usecase.ImportAdsRequest{OwnerID: owner, Ads: slices.Repeat([]usecase.ImportedAd{{Title: "bike", PhotoURL: "https://example.com/bike.jpg"}}, 10)}

		_, err := importAds(ctx, req)
		require.NoError(t, err)
		require.Len(t, publish(t, owner, 6), 5)

		_, err = importAds(ctx, req)
		require.NoError(t, err)
	})

	t.Run("a slot is available again after 24 hours", func(t *testing.T) {
		db, err := sql.Open("pgx", os.Getenv("TEST_DATABASE_URL"))
		require.NoError(t, err)
		t.Cleanup(func() { _ = db.Close() })

		owner := newUserID()
		require.Len(t, publish(t, owner, 5), 5)

		// Age the two oldest publications.
		_, err = db.ExecContext(ctx, `
			UPDATE ad_publications SET published_at = published_at - interval '24 hours'
			WHERE ctid IN (SELECT ctid FROM ad_publications WHERE user_id = $1::uuid ORDER BY published_at LIMIT 2)`, string(owner))
		require.NoError(t, err)

		assert.Len(t, publish(t, owner, 5), 2)
	})
}
