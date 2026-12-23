package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/model"
)

func TestRequireAuth(t *testing.T) {
	serve := func(header string) (*httptest.ResponseRecorder, model.UserID) {
		var userID model.UserID
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", header)

		rec := httptest.NewRecorder()
		RequireAuth(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			userID = UserIDFromRequest(r)
		})).ServeHTTP(rec, req)

		return rec, userID
	}

	rec, userID := serve("ABCDEF00-0000-0000-0000-000000000001")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, model.UserID("abcdef00-0000-0000-0000-000000000001"), userID)

	for _, header := range []string{"", "alice"} {
		rec, userID := serve(header)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.JSONEq(t, `{"error":"missing or invalid Authorization header"}`, rec.Body.String())
		assert.Empty(t, userID)
	}
}

func TestTimeout(t *testing.T) {
	Timeout(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		deadline, ok := r.Context().Deadline()
		assert.True(t, ok)
		assert.WithinDuration(t, time.Now().Add(time.Minute), deadline, 10*time.Second)
	}), time.Minute).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
}
