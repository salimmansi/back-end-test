package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/respond"
)

// internalError logs an unexpected error and hides it from the client.
func internalError(rw http.ResponseWriter, r *http.Request, err error) {
	// The client is gone: this is not a failure of the service.
	if !errors.Is(err, context.Canceled) {
		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	}

	respond.Error(rw, http.StatusInternalServerError, "internal error")
}
