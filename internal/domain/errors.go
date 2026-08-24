package domain

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrConflict           = errors.New("conflict")
	ErrInvalid            = errors.New("invalid input")
	ErrInvalidState       = errors.New("invalid state")
	ErrObservationMissing = errors.New("insufficient observations")
)
