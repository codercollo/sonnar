package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/codercollo/sonnar/backend/internal/domain"
)

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteError(w http.ResponseWriter, status int, code, message string, fields map[string]string) {
	WriteJSON(w, status, errorEnvelope{
		Error: errorBody{
			Code:    code,
			Message: message,
			Fields:  fields,
		},
	})
}

func MapDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		WriteError(w, http.StatusNotFound, "not_found", "resource not found", nil)
	case errors.Is(err, domain.ErrFaceUnavailable):
		WriteError(w, http.StatusConflict, "face_unavailable", "face is not available for the requested dates", nil)
	case errors.Is(err, domain.ErrBookingConflict), errors.Is(err, domain.ErrFaceUnavailable):
		WriteError(w, http.StatusConflict, "face_unavailable", "face is not available for the requested dates", nil)
	case errors.Is(err, domain.ErrConflict):
		WriteError(w, http.StatusConflict, "conflict", "resource conflict", nil)
	case errors.Is(err, domain.ErrValidation):
		WriteError(w, http.StatusUnprocessableEntity, "validation_failed", "validation failed", nil)
	case errors.Is(err, domain.ErrInvalidCredentials), errors.Is(err, domain.ErrTokenInvalid):
		WriteError(w, http.StatusUnauthorized, "unauthorized", "invalid or expired credentials", nil)
	case errors.Is(err, domain.ErrUnauthorized):
		WriteError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
	case errors.Is(err, domain.ErrAccountInactive):
		WriteError(w, http.StatusForbidden, "account_inactive", "account is not activated", nil)
	case errors.Is(err, domain.ErrAccountDisabled):
		WriteError(w, http.StatusForbidden, "account_disabled", "account is disabled", nil)
	case errors.Is(err, domain.ErrForbidden):
		WriteError(w, http.StatusForbidden, "forbidden", "permission denied", nil)
	default:
		WriteError(w, http.StatusInternalServerError, "internal_error", "unexpected error", nil)
	}
}
