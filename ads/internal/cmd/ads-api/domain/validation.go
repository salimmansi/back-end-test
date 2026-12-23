package domain

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ErrInvalidAd is returned when the content of an ad is not acceptable. The message of the error wrapping it is meant for the user.
var ErrInvalidAd = errors.New("invalid ad")

// ValidateAd checks the content of an ad before its creation.
func ValidateAd(title string, priceCents int64, photoURL string) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidAd)
	}

	// PostgreSQL cannot store this character.
	if strings.ContainsRune(title, 0) {
		return fmt.Errorf("%w: title contains a forbidden character", ErrInvalidAd)
	}

	if priceCents < 0 {
		return fmt.Errorf("%w: price is negative", ErrInvalidAd)
	}

	photo, err := url.Parse(photoURL)
	if err != nil || (photo.Scheme != "http" && photo.Scheme != "https") || photo.Host == "" {
		return fmt.Errorf("%w: photo_url is not a valid http(s) URL", ErrInvalidAd)
	}

	return nil
}
