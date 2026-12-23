package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestHandlerListAds(t *testing.T) {
	createdAt := time.Date(2024, 3, 1, 12, 0, 0, 123456000, time.UTC)

	serve := func(query string, listAds usecase.ListAdsFunc) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		NewRouter(Usecases{ListAds: listAds}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ads"+query, nil))

		return rec
	}

	t.Run("returns 200 with ads JSON on success", func(t *testing.T) {
		rec := serve("", func(context.Context, usecase.ListAdsRequest) (usecase.AdPage, error) {
			return usecase.AdPage{Ads: []domain.Ad{
				{ID: 1, Title: "bike", Price: 5050, PhotoURL: "https://example.com/bike.jpg", UserID: testUserID, CreatedAt: createdAt},
			}}, nil
		})

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
		assert.JSONEq(t, `{"ads":[{
			"id": 1, "title": "bike", "price": 50.50, "price_cents": 5050, "photo_url": "https://example.com/bike.jpg",
			"user_id": "00000000-0000-0000-0000-000000000001", "created_at": "2024-03-01T12:00:00.123456Z"
		}]}`, rec.Body.String())
	})

	t.Run("returns 200 with empty ads array when no results", func(t *testing.T) {
		rec := serve("", func(context.Context, usecase.ListAdsRequest) (usecase.AdPage, error) { return usecase.AdPage{}, nil })

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `{"ads":[]}`, rec.Body.String())
	})

	for query, want := range map[string]usecase.ListAdsRequest{
		"": {},
		"?title=bike&user_id=" + testUserID + "&min_price_cents=1000&max_price_cents=50000&limit=20": {
			Title: "bike", OwnerID: testUserID, MinPriceCents: 1000, MaxPriceCents: 50000, Limit: 20,
		},
		"?min_price=10.29&max_price=500": {MinPriceCents: 1029, MaxPriceCents: 50000},
	} {
		t.Run("forwards query params to the usecase: "+query, func(t *testing.T) {
			var received usecase.ListAdsRequest

			rec := serve(query, func(_ context.Context, req usecase.ListAdsRequest) (usecase.AdPage, error) {
				received = req
				return usecase.AdPage{}, nil
			})

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, want, received)
		})
	}

	t.Run("accepts the cursor it returned", func(t *testing.T) {
		next := domain.AdCursor{CreatedAt: createdAt, ID: 42}

		rec := serve("", func(context.Context, usecase.ListAdsRequest) (usecase.AdPage, error) {
			return usecase.AdPage{Next: &next}, nil
		})

		var first listAdsResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &first))
		require.NotEmpty(t, first.NextCursor)

		var received usecase.ListAdsRequest
		serve("?cursor="+first.NextCursor, func(_ context.Context, req usecase.ListAdsRequest) (usecase.AdPage, error) {
			received = req
			return usecase.AdPage{}, nil
		})

		assert.Equal(t, &next, received.After)
	})

	for _, query := range []string{
		"min_price_cents=not-a-number", "max_price_cents=abc", "min_price=abc", "max_price=1.999", "min_price=10&min_price_cents=1000",
		"user_id=alice", "title=%00", "title=%ff", "limit=0", "limit=101", "limit=abc", "cursor=abc", "cursor=!",
	} {
		t.Run("returns 400 on "+query, func(t *testing.T) {
			rec := serve("?"+query, func(context.Context, usecase.ListAdsRequest) (usecase.AdPage, error) {
				t.Error("usecase should not be called")
				return usecase.AdPage{}, nil
			})

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Contains(t, rec.Body.String(), `"error"`)
		})
	}

	t.Run("returns 500 without details when the usecase errors", func(t *testing.T) {
		rec := serve("", func(context.Context, usecase.ListAdsRequest) (usecase.AdPage, error) {
			return usecase.AdPage{}, errors.New("db down")
		})

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.JSONEq(t, `{"error":"internal error"}`, rec.Body.String())
	})
}
