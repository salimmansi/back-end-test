package usercache_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/usercache"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/model"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg/mock"
)

func TestGetUserByID(t *testing.T) {
	ctx := context.Background()
	alice := usersclient.User{UserID: "user-1", Nickname: "alice"}

	t.Run("fetches a user only once", func(t *testing.T) {
		m := mock.New(t)
		m.On("GetUserByID", ctx, model.UserID("user-1")).Return(alice, nil).Once()
		client := usercache.New(m, 10, time.Hour)

		for range 3 {
			got, err := client.GetUserByID(ctx, "user-1")
			require.NoError(t, err)
			assert.Equal(t, alice, got)
		}
	})

	t.Run("fetches the user again once expired", func(t *testing.T) {
		m := mock.New(t)
		renamed := usersclient.User{UserID: "user-1", Nickname: "alicia"}
		m.On("GetUserByID", ctx, model.UserID("user-1")).Return(alice, nil).Once()
		m.On("GetUserByID", ctx, model.UserID("user-1")).Return(renamed, nil)
		client := usercache.New(m, 10, 10*time.Millisecond)

		_, err := client.GetUserByID(ctx, "user-1")
		require.NoError(t, err)

		assert.Eventually(t, func() bool {
			got, err := client.GetUserByID(ctx, "user-1")
			return err == nil && got == renamed
		}, time.Second, 5*time.Millisecond)
	})

	t.Run("does not cache errors", func(t *testing.T) {
		m := mock.New(t)
		boom := errors.New("users service down")
		m.On("GetUserByID", ctx, model.UserID("user-1")).Return(usersclient.User{}, boom).Once()
		m.On("GetUserByID", ctx, model.UserID("user-1")).Return(alice, nil).Once()
		client := usercache.New(m, 10, time.Hour)

		_, err := client.GetUserByID(ctx, "user-1")
		require.ErrorIs(t, err, boom)

		got, err := client.GetUserByID(ctx, "user-1")
		require.NoError(t, err)
		assert.Equal(t, alice, got)
	})
}
