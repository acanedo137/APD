package common

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// ErrInvalidPage indicates a missing, non-numeric, or non-positive page value.
var ErrInvalidPage = errors.New("invalid page")

// PageNumber parses a one-based page query value.
func PageNumber(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 1, nil
	}
	page, err := strconv.Atoi(value)
	if err != nil || page < 1 {
		return 0, ErrInvalidPage
	}
	return page, nil
}

// SetQueryValue adds a non-empty query parameter to values.
func SetQueryValue(values url.Values, key string, value string) {
	if value != "" {
		values.Set(key, value)
	}
}
