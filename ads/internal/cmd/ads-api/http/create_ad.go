package http

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/respond"
)

type createAdBody struct {
	Title string `json:"title"`
	// Price is in euros. Exactly one of Price and PriceCents is expected.
	Price *price `json:"price,omitempty"`
	// Deprecated: PriceCents is kept for the clients that do not send Price yet.
	PriceCents *int64 `json:"price_cents,omitempty"`
	PhotoURL   string `json:"photo_url"`
}

// priceCents returns the price of the ad, given either in euros or in cents.
func (b createAdBody) priceCents() (int64, error) {
	switch {
	case b.Price != nil && b.PriceCents != nil:
		return 0, errors.New("price and price_cents are mutually exclusive")
	case b.Price != nil:
		return int64(*b.Price), nil
	case b.PriceCents != nil:
		return *b.PriceCents, nil
	default:
		return 0, errors.New("price is required")
	}
}

type createAdResponse struct {
	ID int64 `json:"id"`
}

// handlerCreateAd serves POST /ads.
func handlerCreateAd(createAd usecase.CreateAdFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		var body createAdBody
		if !readBody(rw, r, &body) {
			return
		}

		priceCents, err := body.priceCents()
		if err != nil {
			respond.Error(rw, http.StatusBadRequest, err.Error())
			return
		}

		adID, err := createAd(r.Context(), usecase.CreateAdRequest{
			Title:      body.Title,
			PriceCents: priceCents,
			PhotoURL:   body.PhotoURL,
			OwnerID:    middleware.UserIDFromRequest(r),
		})
		if err != nil {
			var quotaErr usecase.QuotaExceededError
			if errors.As(err, &quotaErr) {
				// Rounded up, so that a client waiting exactly this long is not refused again.
				rw.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(quotaErr.RetryAfter.Seconds()))))
				respond.Error(rw, http.StatusTooManyRequests, fmt.Sprintf("at most %d ads can be published per %.0f hours", usecase.MaxPublications, usecase.PublicationWindow.Hours()))
				return
			}

			if errors.Is(err, domain.ErrInvalidAd) {
				respond.Error(rw, http.StatusBadRequest, err.Error())
				return
			}

			internalError(rw, r, err)
			return
		}

		respond.JSON(rw, http.StatusCreated, createAdResponse{ID: int64(adID)})
	}
}
