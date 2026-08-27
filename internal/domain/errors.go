package domain

import "errors"

type ValidationFault struct {
	detail string
	cause  error
}

func NewValidationFault(err error) ValidationFault {
	return ValidationFault{detail: err.Error(), cause: err}
}
func (e ValidationFault) Error() string { return e.detail }
func (e ValidationFault) Unwrap() error { return e.cause }

var (
	ErrNotFound           = errors.New("not found")
	ErrConflict           = errors.New("conflict")
	ErrInvalid            = errors.New("invalid input")
	ErrInvalidState       = errors.New("invalid state")
	ErrObservationMissing = errors.New("insufficient observations")
)
