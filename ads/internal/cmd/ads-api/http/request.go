package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/common/respond"
)

// maxBodyBytes leaves about 1 KiB per ad for the largest import.
const maxBodyBytes = 1 << 20

func adIDFromURL(r *http.Request) (domain.AdID, error) {
	raw := r.PathValue("adID")

	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("ad id %q is not a number", raw)
	}

	return domain.AdID(id), nil
}

// readBody decodes the JSON body into target. When it cannot, it answers the request and returns false.
func readBody(rw http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(rw, r.Body, maxBodyBytes)

	err := decodeBody(r.Body, target)
	if err == nil {
		return true
	}

	if tooLarge := (*http.MaxBytesError)(nil); errors.As(err, &tooLarge) {
		respond.Error(rw, http.StatusRequestEntityTooLarge, "request body is too large")
	} else {
		respond.Error(rw, http.StatusBadRequest, err.Error())
	}

	return false
}

func decodeBody(body io.Reader, target any) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("unable to decode request body: %w", err)
	}

	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return fmt.Errorf("unable to decode request body: %w", err)
		}

		return errors.New("request body contains more than one JSON value")
	}

	return nil
}
