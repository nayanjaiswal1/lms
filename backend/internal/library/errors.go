package library

import "errors"

var (
	ErrNotFound = errors.New("library: not found")

	ErrInvalidKind = errors.New("library: invalid kind")

	ErrItemNotEligible = errors.New("library: item is not eligible for placement")
)
