package http

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
)

// maxPrice keeps parsed prices within the 15 significant digits a float64 represents faithfully.
const maxPrice = 1e13

// price is an amount in euro cents, exposed by the API as a decimal number of euros. It is never computed with floating-point arithmetic.
type price int64

// MarshalJSON writes the price in euros, for example 150.50.
func (p price) MarshalJSON() ([]byte, error) {
	sign, euros, cents := "", int64(p)/100, int64(p)%100
	if p < 0 {
		sign, euros, cents = "-", -euros, -cents
	}

	return fmt.Appendf(nil, "%s%d.%02d", sign, euros, cents), nil
}

// UnmarshalJSON reads a price in euros.
func (p *price) UnmarshalJSON(raw []byte) error {
	parsed, err := parsePrice(string(raw))
	if err != nil {
		return err
	}

	*p = parsed

	return nil
}

// parsePrice converts an amount in euros to cents, refusing to round it.
func parsePrice(raw string) (price, error) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.Abs(value) >= maxPrice {
		return 0, fmt.Errorf("price %q is not a valid amount", raw)
	}

	// The shortest decimal form gives back the digits the client sent, without exponent: shifting them is exact, unlike value * 100.
	euros, cents, _ := strings.Cut(strconv.FormatFloat(value, 'f', -1, 64), ".")
	if len(cents) > 2 {
		return 0, fmt.Errorf("price %q has more than 2 decimals", raw)
	}

	total, err := strconv.ParseInt(euros+cents+strings.Repeat("0", 2-len(cents)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("price %q is not a valid amount", raw)
	}

	return price(total), nil
}

// priceFilterCents reads a price filter given either in euros (name) or in cents (the deprecated name_cents). It returns 0, meaning no filter, when both are absent.
func priceFilterCents(query url.Values, name string) (int64, error) {
	euros, cents := query.Get(name), query.Get(name+"_cents")

	switch {
	case euros != "" && cents != "":
		return 0, fmt.Errorf("%s and %s_cents are mutually exclusive", name, name)
	case euros != "":
		parsed, err := parsePrice(euros)
		return int64(parsed), err
	case cents != "":
		parsed, err := strconv.ParseInt(cents, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%s_cents %q is not a valid amount", name, cents)
		}

		return parsed, nil
	default:
		return 0, nil
	}
}
