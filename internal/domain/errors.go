package domain

import "errors"

type ValidationFault struct{ detail string }

func NewValidationFault(err error) ValidationFault { return ValidationFault{detail: err.Error()} }
func (e ValidationFault) Error() string            { return e.detail }

var (
	ErrNotFound           = errors.New("not found")
	ErrConflict           = errors.New("conflict")
	ErrInvalid            = errors.New("invalid input")
	ErrInvalidState       = errors.New("invalid state")
	ErrObservationMissing = errors.New("insufficient observations")
)
