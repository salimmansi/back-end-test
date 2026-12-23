package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

const testUserID = "00000000-0000-0000-0000-000000000001"

func TestReadBody(t *testing.T) {
	for name, tt := range map[string]struct {
		body string
		want int
	}{
		"accepts a JSON object":          {body: `{"id": 1}`, want: http.StatusOK},
		"rejects an unknown field":       {body: `{"id": 1, "name": "x"}`, want: http.StatusBadRequest},
		"rejects content after the JSON": {body: `{"id": 1} {"id": 2}`, want: http.StatusBadRequest},
		"rejects an empty body":          {body: ``, want: http.StatusBadRequest},
		"rejects a body that is too big": {body: strings.Repeat(" ", maxBodyBytes+1), want: http.StatusRequestEntityTooLarge},
	} {
		t.Run(name, func(t *testing.T) {
			var target struct{ ID int }

			rec := httptest.NewRecorder()
			ok := readBody(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body)), &target)

			assert.Equal(t, tt.want == http.StatusOK, ok)
			assert.Equal(t, tt.want, rec.Code)
		})
	}
}
