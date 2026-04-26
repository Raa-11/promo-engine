package presentation

import (
	"encoding/json"
	"errors"
	"net/http"

	"promo-engine/business"
	"promo-engine/presentation/schema"
)

func writeJSON[T any](w http.ResponseWriter, status int, v T) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeSuccess[T any](w http.ResponseWriter, status int, data T) {
	resp := schema.Response[T]{
		Code:    status,
		Message: "success",
		Data:    data,
	}
	writeJSON(w, status, resp)
}

func writeError(w http.ResponseWriter, status int, message string) {
	resp := schema.Response[struct{}]{
		Code:    status,
		Message: message,
	}
	writeJSON(w, status, resp)
}

func httpStatusFromErr(err error) int {
	var valErr *business.RequestValidationError
	switch {
	case errors.As(err, &valErr):
		return http.StatusBadRequest
	case errors.Is(err, business.ErrVoucherCodeNotFound),
		errors.Is(err, business.ErrClaimNotFound):
		return http.StatusNotFound
	case errors.Is(err, business.ErrVoucherCodeAlreadyExists),
		errors.Is(err, business.ErrAlreadyClaimed),
		errors.Is(err, business.ErrAlreadyRedeemed):
		return http.StatusConflict
	case errors.Is(err, business.ErrVoucherExpired),
		errors.Is(err, business.ErrMaxUsesReached),
		errors.Is(err, business.ErrBelowMinAmount):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}
