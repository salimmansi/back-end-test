package middleware

import (
	"context"
	"net/http"
	"time"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/model"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/respond"
)

type contextKey string

const contextKeyUserID contextKey = "user_id"

// RequireAuth rejects requests that do not carry a valid user ID in the Authorization header and makes the authenticated user available to the handler through the request context.
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		userID, err := model.ParseUserID(r.Header.Get("Authorization"))
		if err != nil {
			respond.Error(rw, http.StatusUnauthorized, "missing or invalid Authorization header")

			return
		}

		next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), contextKeyUserID, userID)))
	})
}

// UserIDFromRequest returns the authenticated user set by RequireAuth.
func UserIDFromRequest(r *http.Request) model.UserID {
	userID, _ := r.Context().Value(contextKeyUserID).(model.UserID)

	return userID
}

// Timeout cancels the context of requests lasting longer than the given duration, so that they stop holding resources such as database connections.
func Timeout(next http.Handler, duration time.Duration) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), duration)
		defer cancel()

		next.ServeHTTP(rw, r.WithContext(ctx))
	})
}
