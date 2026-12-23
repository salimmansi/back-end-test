package model

import (
	"errors"
	"regexp"
	"strings"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

// UserID uniquely identifies a user.
type UserID string

// ParseUserID reads a user ID coming from outside the service. The result is in lower case, so that two IDs can be compared.
func ParseUserID(raw string) (UserID, error) {
	id := strings.ToLower(strings.TrimSpace(raw))
	if !uuidPattern.MatchString(id) {
		return "", errors.New("user id is not a valid UUID")
	}

	return UserID(id), nil
}

// String returns the raw identifier.
func (id UserID) String() string { return string(id) }
