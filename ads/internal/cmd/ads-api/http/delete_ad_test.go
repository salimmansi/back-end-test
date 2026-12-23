package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
)

func TestHandlerDeleteAd(t *testing.T) {
	// The requests go through NewRouter so that the route and its authentication are covered too.
	serve := func(path, userID string, deleteAd usecase.DeleteAdFunc) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodDelete, path, nil)
		if userID != "" {
			req.Header.Set("Authorization", userID)
		}

		rec := httptest.NewRecorder()
		NewRouter(Usecases{DeleteAd: deleteAd}).ServeHTTP(rec, req)

		return rec
	}

	results := []struct {
		name string
		err  error
		want int
	}{
		{name: "returns 204 on success", err: nil, want: http.StatusNoContent},
		{name: "returns 404 when the ad does not exist", err: fmt.Errorf("wrapped: %w", adsdao.ErrNotFound), want: http.StatusNotFound},
		{name: "returns 403 when the ad belongs to someone else", err: fmt.Errorf("wrapped: %w", usecase.ErrNotOwner), want: http.StatusForbidden},
		{name: "returns 500 on unexpected error", err: errors.New("db down"), want: http.StatusInternalServerError},
	}
	for _, tt := range results {
		t.Run(tt.name, func(t *testing.T) {
			var received usecase.DeleteAdRequest

			rec := serve("/ads/42", testUserID, func(_ context.Context, req usecase.DeleteAdRequest) error {
				received = req
				return tt.err
			})

			assert.Equal(t, tt.want, rec.Code)
			assert.NotContains(t, rec.Body.String(), "db down")
			assert.Equal(t, usecase.DeleteAdRequest{AdID: 42, RequesterID: testUserID}, received)
		})
	}

	rejected := []struct {
		name, path, userID string
		want               int
	}{
		{name: "returns 400 when adID is not a number", path: "/ads/abc", userID: testUserID, want: http.StatusBadRequest},
		{name: "returns 401 when Authorization header is missing", path: "/ads/42", want: http.StatusUnauthorized},
	}
	for _, tt := range rejected {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(tt.path, tt.userID, func(context.Context, usecase.DeleteAdRequest) error {
				t.Error("usecase should not be called")
				return nil
			})

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}
