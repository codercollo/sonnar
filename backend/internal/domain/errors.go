package domain

import "errors"

var (
	ErrNotFound        = errors.New("not_found")
	ErrConflict        = errors.New("conflict")
	ErrFaceUnavailable = errors.New("face_unavailable")
	ErrValidation      = errors.New("validation_failed")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrForbidden       = errors.New("forbidden")
	ErrTenantNotSet    = errors.New("tenant_not_set")
	ErrInternal        = errors.New("internal_error")
)
