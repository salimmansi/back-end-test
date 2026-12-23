// Package respond writes JSON responses.
package respond

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// JSON writes body with the given status.
func JSON(rw http.ResponseWriter, status int, body any) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(status)

	if err := json.NewEncoder(rw).Encode(body); err != nil {
		slog.Warn("unable to write response", "error", err)
	}
}

// Error writes a message meant for the client: it must not reveal internal details.
func Error(rw http.ResponseWriter, status int, message string) {
	JSON(rw, status, map[string]string{"error": message})
}
