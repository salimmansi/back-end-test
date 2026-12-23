package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateAd(t *testing.T) {
	const photo = "https://example.com/bike.jpg"

	assert.NoError(t, ValidateAd("bike", 5000, photo))
	assert.NoError(t, ValidateAd("free bike", 0, photo))

	for name, err := range map[string]error{
		"empty title":        ValidateAd("", 5000, photo),
		"blank title":        ValidateAd("  ", 5000, photo),
		"NUL in title":       ValidateAd("bi\x00ke", 5000, photo),
		"negative price":     ValidateAd("bike", -1, photo),
		"empty photo":        ValidateAd("bike", 5000, ""),
		"relative photo":     ValidateAd("bike", 5000, "/bike.jpg"),
		"photo without host": ValidateAd("bike", 5000, "https://"),
		"dangerous photo":    ValidateAd("bike", 5000, "javascript:alert(1)"),
	} {
		assert.ErrorIs(t, err, ErrInvalidAd, name)
	}
}
