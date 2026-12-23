package postgres

import (
	"context"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
)

func TestStartImport(t *testing.T) {
	ctx := context.Background()
	key := adsdao.ImportKey{OwnerID: "user-1", IdempotencyKey: "key-1"}

	t.Run("records a new import", func(t *testing.T) {
		dao, mock := newMockDAO(t)
		mock.ExpectExec("INSERT INTO ad_imports").
			WithArgs("user-1", "key-1", "hash").
			WillReturnResult(sqlmock.NewResult(0, 1))

		previous, err := dao.StartImport(ctx, key, "hash")

		require.NoError(t, err)
		assert.Nil(t, previous)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns the import already recorded", func(t *testing.T) {
		dao, mock := newMockDAO(t)
		mock.ExpectExec("INSERT INTO ad_imports").
			WithArgs("user-1", "key-1", "hash").
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectQuery("SELECT request_hash, ad_ids FROM ad_imports").
			WithArgs("user-1", "key-1").
			WillReturnRows(sqlmock.NewRows([]string{"request_hash", "ad_ids"}).AddRow("old-hash", []byte("[7, 8]")))

		previous, err := dao.StartImport(ctx, key, "hash")

		require.NoError(t, err)
		assert.Equal(t, &adsdao.Import{RequestHash: "old-hash", AdIDs: []domain.AdID{7, 8}}, previous)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns error on query failure", func(t *testing.T) {
		dao, mock := newMockDAO(t)
		boom := errors.New("db down")
		mock.ExpectExec("INSERT INTO ad_imports").WillReturnError(boom)

		_, err := dao.StartImport(ctx, key, "hash")

		require.ErrorIs(t, err, boom)
	})
}

func TestFinishImport(t *testing.T) {
	ctx := context.Background()
	key := adsdao.ImportKey{OwnerID: "user-1", IdempotencyKey: "key-1"}

	t.Run("saves the created ads", func(t *testing.T) {
		dao, mock := newMockDAO(t)
		mock.ExpectExec("UPDATE ad_imports").
			WithArgs("user-1", "key-1", "[7,8]").
			WillReturnResult(sqlmock.NewResult(0, 1))

		require.NoError(t, dao.FinishImport(ctx, key, []domain.AdID{7, 8}))
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns error on query failure", func(t *testing.T) {
		dao, mock := newMockDAO(t)
		boom := errors.New("db down")
		mock.ExpectExec("UPDATE ad_imports").WillReturnError(boom)

		require.ErrorIs(t, dao.FinishImport(ctx, key, nil), boom)
	})
}
