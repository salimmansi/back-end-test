package http

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/model"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/respond"
)

type listAdsItem struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Price price  `json:"price"`
	// Deprecated: PriceCents is kept for the clients that do not read Price yet.
	PriceCents int64     `json:"price_cents"`
	PhotoURL   string    `json:"photo_url"`
	UserID     string    `json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type listAdsResponse struct {
	Ads []listAdsItem `json:"ads"`
	// NextCursor is absent on the last page.
	NextCursor string `json:"next_cursor,omitempty"`
}

func adToListAdsItem(a domain.Ad) listAdsItem {
	return listAdsItem{
		ID:         int64(a.ID),
		Title:      a.Title,
		Price:      price(a.Price),
		PriceCents: a.Price,
		PhotoURL:   a.PhotoURL,
		UserID:     a.UserID.String(),
		CreatedAt:  a.CreatedAt.UTC(),
	}
}

// handlerListAds serves GET /ads.
func handlerListAds(listAds usecase.ListAdsFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		req, err := parseListAdsQuery(r.URL.Query())
		if err != nil {
			respond.Error(rw, http.StatusBadRequest, err.Error())
			return
		}

		page, err := listAds(r.Context(), req)
		if err != nil {
			internalError(rw, r, err)
			return
		}

		response := listAdsResponse{Ads: make([]listAdsItem, 0, len(page.Ads))}
		for _, a := range page.Ads {
			response.Ads = append(response.Ads, adToListAdsItem(a))
		}

		if page.Next != nil {
			response.NextCursor = encodeCursor(*page.Next)
		}

		respond.JSON(rw, http.StatusOK, response)
	}
}

func parseListAdsQuery(q url.Values) (usecase.ListAdsRequest, error) {
	var err error

	req := usecase.ListAdsRequest{Title: q.Get("title")}

	// PostgreSQL would refuse such a text.
	if !utf8.ValidString(req.Title) || strings.ContainsRune(req.Title, 0) {
		return req, errors.New("title is not a valid text")
	}

	if raw := q.Get("user_id"); raw != "" {
		if req.OwnerID, err = model.ParseUserID(raw); err != nil {
			return req, err
		}
	}

	if req.MinPriceCents, err = priceFilterCents(q, "min_price"); err != nil {
		return req, err
	}

	if req.MaxPriceCents, err = priceFilterCents(q, "max_price"); err != nil {
		return req, err
	}

	if raw := q.Get("limit"); raw != "" {
		req.Limit, err = strconv.Atoi(raw)
		if err != nil || req.Limit < 1 || req.Limit > usecase.MaxPageSize {
			return req, fmt.Errorf("limit must be between 1 and %d", usecase.MaxPageSize)
		}
	}

	if raw := q.Get("cursor"); raw != "" {
		cursor, err := decodeCursor(raw)
		if err != nil {
			return req, err
		}

		req.After = &cursor
	}

	return req, nil
}

// encodeCursor makes the cursor opaque, so that clients do not depend on its content. PostgreSQL stores dates with a microsecond precision.
func encodeCursor(c domain.AdCursor) string {
	return base64.RawURLEncoding.EncodeToString(fmt.Appendf(nil, "%d:%d", c.CreatedAt.UnixMicro(), c.ID))
}

func decodeCursor(raw string) (domain.AdCursor, error) {
	decoded, decodeErr := base64.RawURLEncoding.DecodeString(raw)
	rawTime, rawID, _ := strings.Cut(string(decoded), ":")
	micros, timeErr := strconv.ParseInt(rawTime, 10, 64)
	id, idErr := strconv.ParseInt(rawID, 10, 64)

	if errors.Join(decodeErr, timeErr, idErr) != nil {
		return domain.AdCursor{}, errors.New("cursor is invalid")
	}

	return domain.AdCursor{CreatedAt: time.UnixMicro(micros).UTC(), ID: domain.AdID(id)}, nil
}
