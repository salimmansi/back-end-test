package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestHandlerImportAds(t *testing.T) {
	const validBody = `{"ads":[{"title":"bike","price":50,"photo_url":"u1"},{"title":"car","price_cents":200000,"photo_url":"u2"}]}`

	// The requests go through NewRouter so that the route and its authentication are covered too.
	serve := func(body string, headers map[string]string, importAds usecase.ImportAdsFunc) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/ads/import", strings.NewReader(body))
		for name, value := range headers {
			req.Header.Set(name, value)
		}

		rec := httptest.NewRecorder()
		NewRouter(Usecases{ImportAds: importAds}).ServeHTTP(rec, req)

		return rec
	}

	t.Run("returns 201 with all generated IDs on success", func(t *testing.T) {
		var received usecase.ImportAdsRequest

		rec := serve(validBody, map[string]string{"Authorization": testUserID, "Idempotency-Key": "key-1"},
			func(_ context.Context, req usecase.ImportAdsRequest) ([]domain.AdID, error) {
				received = req
				return []domain.AdID{10, 11}, nil
			})

		require.Equal(t, http.StatusCreated, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
		assert.JSONEq(t, `{"ids":[10,11]}`, rec.Body.String())
		assert.Equal(t, usecase.ImportAdsRequest{
			OwnerID:        testUserID,
			IdempotencyKey: "key-1",
			Ads: []usecase.ImportedAd{
				{Title: "bike", PriceCents: 5000, PhotoURL: "u1"},
				{Title: "car", PriceCents: 200000, PhotoURL: "u2"},
			},
		}, received)
	})

	t.Run("returns 201 with empty IDs when body has no ads", func(t *testing.T) {
		rec := serve(`{"ads":[]}`, map[string]string{"Authorization": testUserID},
			func(context.Context, usecase.ImportAdsRequest) ([]domain.AdID, error) { return nil, nil })

		require.Equal(t, http.StatusCreated, rec.Code)
		assert.JSONEq(t, `{"ids":[]}`, rec.Body.String())
	})

	for name, tt := range map[string]struct {
		err  error
		want int
	}{
		"returns 413 when there are too many ads":     {err: fmt.Errorf("wrapped: %w", usecase.ErrTooManyAds), want: http.StatusRequestEntityTooLarge},
		"returns 422 when the key was used elsewhere": {err: usecase.ErrIdempotencyKeyReused, want: http.StatusUnprocessableEntity},
		"returns 400 when an ad is invalid":           {err: domain.ErrInvalidAd, want: http.StatusBadRequest},
		"returns 500 on unexpected error":             {err: errors.New("db down"), want: http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			rec := serve(validBody, map[string]string{"Authorization": testUserID},
				func(context.Context, usecase.ImportAdsRequest) ([]domain.AdID, error) { return nil, tt.err })

			assert.Equal(t, tt.want, rec.Code)
			assert.NotContains(t, rec.Body.String(), "db down")
		})
	}

	for name, tt := range map[string]struct {
		body    string
		headers map[string]string
		want    int
	}{
		"returns 401 when Authorization header is missing": {body: validBody, want: http.StatusUnauthorized},
		"returns 400 on invalid body":                      {body: "", headers: map[string]string{"Authorization": testUserID}, want: http.StatusBadRequest},
		"returns 400 when one of the prices is missing": {
			body:    `{"ads":[{"title":"bike","price":50,"photo_url":"u1"},{"title":"car","photo_url":"u2"}]}`,
			headers: map[string]string{"Authorization": testUserID},
			want:    http.StatusBadRequest,
		},
		"returns 400 when the idempotency key is too long": {
			body:    validBody,
			headers: map[string]string{"Authorization": testUserID, "Idempotency-Key": strings.Repeat("k", maxIdempotencyKeyLength+1)},
			want:    http.StatusBadRequest,
		},
	} {
		t.Run(name, func(t *testing.T) {
			rec := serve(tt.body, tt.headers, func(context.Context, usecase.ImportAdsRequest) ([]domain.AdID, error) {
				t.Error("usecase should not be called")
				return nil, nil
			})

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}
