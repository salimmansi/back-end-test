package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
)

// maxIdempotencyKeyLength bounds what a client can make us store and index.
const maxIdempotencyKeyLength = 255

type importAdsBody struct {
	Ads []createAdBody `json:"ads"`
}

type importAdsResponse struct {
	IDs []int64 `json:"ids"`
}

// handlerImportAds serves POST /ads/import.
func handlerImportAds(importAds usecase.ImportAdsFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		var body importAdsBody
		if err := decodeBody(r, &body); err != nil {
			rw.WriteHeader(http.StatusBadRequest)
			return
		}

		req := usecase.ImportAdsRequest{
			OwnerID:        middleware.UserIDFromRequest(r),
			IdempotencyKey: r.Header.Get("Idempotency-Key"),
			Ads:            make([]usecase.ImportedAd, 0, len(body.Ads)),
		}

		if len(req.IdempotencyKey) > maxIdempotencyKeyLength {
			rw.WriteHeader(http.StatusBadRequest)
			return
		}

		for _, item := range body.Ads {
			priceCents, err := item.priceCents()
			if err != nil {
				rw.WriteHeader(http.StatusBadRequest)
				return
			}

			req.Ads = append(req.Ads, usecase.ImportedAd{
				Title:      item.Title,
				PriceCents: priceCents,
				PhotoURL:   item.PhotoURL,
			})
		}

		adIDs, err := importAds(r.Context(), req)
		if err != nil {
			switch {
			case errors.Is(err, usecase.ErrTooManyAds):
				rw.WriteHeader(http.StatusRequestEntityTooLarge)
			case errors.Is(err, usecase.ErrIdempotencyKeyReused):
				rw.WriteHeader(http.StatusUnprocessableEntity)
			default:
				rw.WriteHeader(http.StatusInternalServerError)
			}

			return
		}

		ids := make([]int64, 0, len(adIDs))
		for _, id := range adIDs {
			ids = append(ids, int64(id))
		}

		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(rw).Encode(importAdsResponse{IDs: ids})
	}
}
