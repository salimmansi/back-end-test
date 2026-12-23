package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao/mock"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usecase"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
	usersapi "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg/api"
	usersmock "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg/mock"
)

func TestGetAdByID(t *testing.T) {
	ctx := context.Background()
	ad := domain.Ad{ID: 42, Title: "bike", Price: 5000, UserID: "user-1"}

	t.Run("returns the ad with the name of its owner", func(t *testing.T) {
		m, users := mock.New(t), usersmock.New(t)
		m.On("GetAdByID", ctx, domain.AdID(42)).Return(ad, nil)
		users.On("GetUserByID", ctx, domain.UserID("user-1")).Return(usersclient.User{UserID: "user-1", Nickname: "alice"}, nil)

		got, err := usecase.NewGetAdByIDFunc(m, users)(ctx, 42)

		require.NoError(t, err)
		assert.Equal(t, usecase.AdDetails{Ad: ad, Username: "alice"}, got)
	})

	for name, usersErr := range map[string]error{
		"returns the ad without username when the owner is unknown":         usersapi.ErrNotFound,
		"returns the ad without username when the users service is failing": errors.New("timeout"),
	} {
		t.Run(name, func(t *testing.T) {
			m, users := mock.New(t), usersmock.New(t)
			m.On("GetAdByID", ctx, domain.AdID(42)).Return(ad, nil)
			users.On("GetUserByID", ctx, domain.UserID("user-1")).Return(usersclient.User{}, usersErr)

			got, err := usecase.NewGetAdByIDFunc(m, users)(ctx, 42)

			require.NoError(t, err)
			assert.Equal(t, usecase.AdDetails{Ad: ad}, got)
		})
	}

	for name, daoErr := range map[string]error{
		"fails when no ad is found": adsdao.ErrNotFound,
		"fails on dao error":        errors.New("connection reset"),
	} {
		t.Run(name, func(t *testing.T) {
			// The users mock has no expectation: calling it would fail the test.
			m, users := mock.New(t), usersmock.New(t)
			m.On("GetAdByID", ctx, domain.AdID(99)).Return(domain.Ad{}, daoErr)

			_, err := usecase.NewGetAdByIDFunc(m, users)(ctx, 99)

			assert.ErrorIs(t, err, daoErr)
		})
	}
}
