package http

import (
	"errors"
	"fmt"
	"net/http"
	"unicode/utf8"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/respond"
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
		if !readBody(rw, r, &body) {
			return
		}

		req := usecase.ImportAdsRequest{
			OwnerID:        middleware.UserIDFromRequest(r),
			IdempotencyKey: r.Header.Get("Idempotency-Key"),
			Ads:            make([]usecase.ImportedAd, 0, len(body.Ads)),
		}

		if len(req.IdempotencyKey) > maxIdempotencyKeyLength || !utf8.ValidString(req.IdempotencyKey) {
			respond.Error(rw, http.StatusBadRequest, "Idempotency-Key is invalid")
			return
		}

		for i, item := range body.Ads {
			priceCents, err := item.priceCents()
			if err != nil {
				respond.Error(rw, http.StatusBadRequest, fmt.Sprintf("ad at index %d: %s", i, err))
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
				respond.Error(rw, http.StatusRequestEntityTooLarge, fmt.Sprintf("at most %d ads can be imported at once", usecase.MaxImportedAds))
			case errors.Is(err, usecase.ErrIdempotencyKeyReused):
				respond.Error(rw, http.StatusUnprocessableEntity, usecase.ErrIdempotencyKeyReused.Error())
			case errors.Is(err, domain.ErrInvalidAd):
				respond.Error(rw, http.StatusBadRequest, err.Error())
			default:
				internalError(rw, r, err)
			}

			return
		}

		ids := make([]int64, 0, len(adIDs))
		for _, id := range adIDs {
			ids = append(ids, int64(id))
		}

		respond.JSON(rw, http.StatusCreated, importAdsResponse{IDs: ids})
	}
}
