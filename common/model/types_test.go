package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseUserID(t *testing.T) {
	got, err := ParseUserID(" ABCDEF00-0000-0000-0000-000000000001 ")
	require.NoError(t, err)
	assert.Equal(t, UserID("abcdef00-0000-0000-0000-000000000001"), got)

	for _, raw := range []string{"", "user-1", "00000000000000000000000000000001", "00000000-0000-0000-0000-00000000000g"} {
		_, err := ParseUserID(raw)
		assert.Error(t, err, raw)
	}
}
