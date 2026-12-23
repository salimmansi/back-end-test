package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
	usersapi "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg/api"
)

type (
	// GetAdByIDFunc returns a single ad. It fails with dao.ErrNotFound when no ad matches the identifier.
	GetAdByIDFunc func(ctx context.Context, id domain.AdID) (AdDetails, error)

	// AdDetails is an ad along with the name of its owner. Username is empty when it could not be resolved.
	AdDetails struct {
		domain.Ad
		Username string
	}

	getAdByID struct {
		adDAO adsdao.DAO
		users usersclient.UserClient
	}
)

// NewGetAdByIDFunc returns a GetAdByIDFunc backed by the given DAO and users client.
func NewGetAdByIDFunc(adDAO adsdao.DAO, users usersclient.UserClient) GetAdByIDFunc {
	return getAdByID{adDAO: adDAO, users: users}.getAdByID
}

func (uc getAdByID) getAdByID(ctx context.Context, id domain.AdID) (AdDetails, error) {
	ad, err := uc.adDAO.GetAdByID(ctx, id)
	if err != nil {
		return AdDetails{}, fmt.Errorf("unable to get ad %s: %w", id, err)
	}

	return AdDetails{Ad: ad, Username: uc.username(ctx, ad)}, nil
}

// username never fails: an ad stays readable without the name of its owner.
func (uc getAdByID) username(ctx context.Context, ad domain.Ad) string {
	user, err := uc.users.GetUserByID(ctx, ad.UserID)
	if err != nil {
		if !errors.Is(err, usersapi.ErrNotFound) {
			slog.WarnContext(ctx, "unable to get the ad owner, username is omitted", "ad_id", ad.ID, "error", err)
		}

		return ""
	}

	return user.Nickname
}
