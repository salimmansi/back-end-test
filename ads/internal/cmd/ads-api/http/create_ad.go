package http

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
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
		if err := decodeBody(r, &body); err != nil {
			rw.WriteHeader(http.StatusBadRequest)
			return
		}

		priceCents, err := body.priceCents()
		if err != nil {
			rw.WriteHeader(http.StatusBadRequest)
			return
		}

		adID, err := createAd(r.Context(), usecase.CreateAdRequest{
			Title:      body.Title,
			PriceCents: priceCents,
			PhotoURL:   body.PhotoURL,
			OwnerID:    middleware.UserIDFromHeader(r),
		})
		if err != nil {
			var quotaErr usecase.QuotaExceededError
			if errors.As(err, &quotaErr) {
				// Rounded up, so that a client waiting exactly this long is not refused again.
				rw.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(quotaErr.RetryAfter.Seconds()))))
				rw.WriteHeader(http.StatusTooManyRequests)
				return
			}

			rw.WriteHeader(http.StatusInternalServerError)
			return
		}

		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(rw).Encode(createAdResponse{ID: int64(adID)})
	}
}
