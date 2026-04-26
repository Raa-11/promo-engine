package business

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrRateLimitExceeded           = errors.New("rate limit exceeded")
	ErrVoucherCodeAlreadyExists    = errors.New("voucher code already exists")
	ErrVoucherCodeNotFound         = errors.New("voucher code not found")
	ErrVoucherExpired              = errors.New("voucher expired")
	ErrMaxUsesReached              = errors.New("max uses reached")
	ErrClaimNotFound               = errors.New("claim not found")
	ErrAlreadyClaimed              = errors.New("already claimed")
	ErrAlreadyRedeemed             = errors.New("already redeemed")
	ErrBelowMinAmount              = errors.New("below minimum transaction amount")
	ErrVoucherInvalidDiscountType  = errors.New("discount_type must be 'flat' or 'percent'")
	ErrVoucherInvalidDiscountValue = errors.New("discount_value must be greater than 0 and at most 100 for percent type")
	ErrVoucherInvalidMaxUses       = errors.New("max_uses must be greater than 0")
	ErrVoucherExpiresAtPast        = errors.New("expires_at must be in the future")
	ErrVoucherInvalidMinAmount     = errors.New("min_transaction_amount must be non-negative")
	ErrEmpty                       = errors.New("can not be empty")
)

type RequestValidationCode string

const (
	RequestValidationCodeRequired        RequestValidationCode = "field_required"
	RequestValidationCodeTooShort        RequestValidationCode = "too_short"
	RequestValidationCodeTooLong         RequestValidationCode = "too_long"
	RequestValidationCodeProhibitedValue RequestValidationCode = "prohibited_value"
	RequestValidationCodeInvalidValue    RequestValidationCode = "invalid_value"
	RequestValidationCodeMustBeFuture    RequestValidationCode = "must_be_future"
)

type RequestValidationIssue struct {
	Code    RequestValidationCode
	Field   string
	Message string
}

type RequestValidationError struct {
	Issues []RequestValidationIssue
}

func (r RequestValidationError) Error() string {
	var s strings.Builder
	s.WriteString(fmt.Sprintf("%d issues found during validation: ", len(r.Issues)))
	for i, issue := range r.Issues {
		s.WriteString(fmt.Sprintf("%s for %s: %s", issue.Code, issue.Field, issue.Message))
		if i != len(r.Issues)-1 {
			s.WriteString(", ")
		}
	}
	return s.String()
}
