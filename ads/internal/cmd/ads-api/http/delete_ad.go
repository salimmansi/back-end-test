package http

import (
	"errors"
	"net/http"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/middleware"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/respond"
)

// handlerDeleteAd serves DELETE /ads/{adID}.
func handlerDeleteAd(deleteAd usecase.DeleteAdFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		adID, err := adIDFromURL(r)
		if err != nil {
			respond.Error(rw, http.StatusBadRequest, err.Error())
			return
		}

		err = deleteAd(r.Context(), usecase.DeleteAdRequest{
			AdID:        adID,
			RequesterID: middleware.UserIDFromRequest(r),
		})

		switch {
		case err == nil:
			rw.WriteHeader(http.StatusNoContent)
		case errors.Is(err, adsdao.ErrNotFound):
			respond.Error(rw, http.StatusNotFound, adsdao.ErrNotFound.Error())
		case errors.Is(err, usecase.ErrNotOwner):
			respond.Error(rw, http.StatusForbidden, usecase.ErrNotOwner.Error())
		default:
			internalError(rw, r, err)
		}
	}
}
