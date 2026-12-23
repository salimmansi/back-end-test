package http

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPriceMarshalJSON(t *testing.T) {
	for cents, want := range map[price]string{
		0:                   "0.00",
		5:                   "0.05",
		15050:               "150.50",
		-5:                  "-0.05",
		-15050:              "-150.50",
		9223372036854775807: "92233720368547758.07",
	} {
		got, err := json.Marshal(cents)

		require.NoError(t, err)
		assert.Equal(t, want, string(got))
	}
}

func TestPriceUnmarshalJSON(t *testing.T) {
	for raw, want := range map[string]price{
		"0":                0,
		"150":              15000,
		"150.5":            15050,
		"150.50":           15050,
		"150.500":          15050,
		"0.29":             29, // 0.29 * 100 is 28.999999999999996 in floating point
		"1.15":             115,
		"1.0E7":            1_000_000_000, // how Java serializes large doubles
		"-0.05":            -5,
		"9999999999999.99": 999_999_999_999_999,
	} {
		t.Run(raw, func(t *testing.T) {
			var got price

			require.NoError(t, json.Unmarshal([]byte(raw), &got))
			assert.Equal(t, want, got)
		})
	}

	for _, raw := range []string{"0.001", "150.555", "1e13", "1e999", "-1e13", `"150"`, "true"} {
		t.Run("rejects "+raw, func(t *testing.T) {
			var got price

			assert.Error(t, json.Unmarshal([]byte(raw), &got))
		})
	}
}

func TestParsePriceRejectsNonNumbers(t *testing.T) {
	for _, raw := range []string{"", "abc", "NaN", "Inf", "12,50"} {
		_, err := parsePrice(raw)

		assert.Error(t, err, raw)
	}
}
