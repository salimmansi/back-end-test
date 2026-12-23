package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLockPublications(t *testing.T) {
	ctx := context.Background()

	t.Run("takes the lock of the user", func(t *testing.T) {
		dao, mock := newMockDAO(t)
		mock.ExpectExec("pg_advisory_xact_lock").WithArgs("user-1").WillReturnResult(sqlmock.NewResult(0, 1))

		require.NoError(t, dao.LockPublications(ctx, "user-1"))
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns error on query failure", func(t *testing.T) {
		dao, mock := newMockDAO(t)
		boom := errors.New("db down")
		mock.ExpectExec("pg_advisory_xact_lock").WillReturnError(boom)

		require.ErrorIs(t, dao.LockPublications(ctx, "user-1"), boom)
	})
}

func TestListPublications(t *testing.T) {
	ctx := context.Background()

	t.Run("returns the time left for each publication", func(t *testing.T) {
		dao, mock := newMockDAO(t)
		mock.ExpectQuery("SELECT").
			WithArgs("user-1", float64(86400)).
			WillReturnRows(sqlmock.NewRows([]string{"seconds"}).AddRow(1.5).AddRow(3600.0))

		got, err := dao.ListPublications(ctx, "user-1", 24*time.Hour)

		require.NoError(t, err)
		assert.Equal(t, []time.Duration{1500 * time.Millisecond, time.Hour}, got)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns error on query failure", func(t *testing.T) {
		dao, mock := newMockDAO(t)
		boom := errors.New("db down")
		mock.ExpectQuery("SELECT").WillReturnError(boom)

		_, err := dao.ListPublications(ctx, "user-1", time.Hour)

		require.ErrorIs(t, err, boom)
	})
}

func TestRecordPublication(t *testing.T) {
	ctx := context.Background()

	t.Run("purges the old publications and adds the new one", func(t *testing.T) {
		dao, mock := newMockDAO(t)
		mock.ExpectExec("DELETE FROM ad_publications").
			WithArgs("user-1", float64(3600)).
			WillReturnResult(sqlmock.NewResult(0, 3))
		mock.ExpectExec("INSERT INTO ad_publications").
			WithArgs("user-1").
			WillReturnResult(sqlmock.NewResult(0, 1))

		require.NoError(t, dao.RecordPublication(ctx, "user-1", time.Hour))
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("returns error on query failure", func(t *testing.T) {
		dao, mock := newMockDAO(t)
		boom := errors.New("db down")
		mock.ExpectExec("DELETE FROM ad_publications").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec("INSERT INTO ad_publications").WillReturnError(boom)

		require.ErrorIs(t, dao.RecordPublication(ctx, "user-1", time.Hour), boom)
	})
}
