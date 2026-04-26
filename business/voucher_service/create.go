package voucher_service

import (
	"context"
	"errors"
	"time"

	"promo-engine/business"
	"promo-engine/primitive"
	"promo-engine/repository"
)

func (s *voucherService) CreateVoucher(ctx context.Context, params business.CreateVoucherParams) (*repository.Voucher, error) {
	if err := validateCreateParams(params); err != nil {
		return nil, err
	}

	voucher, err := s.voucherRepo.Create(ctx, repository.Voucher{
		Code:                 params.Code,
		DiscountType:         params.DiscountType,
		DiscountValue:        params.DiscountValue,
		MaxUses:              params.MaxUses,
		ExpiresAt:            params.ExpiresAt,
		MinTransactionAmount: params.MinTransactionAmount,
	})
	if err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, business.ErrVoucherCodeAlreadyExists
		}
		return nil, err
	}
	return voucher, nil
}

func validateCreateParams(params business.CreateVoucherParams) *business.RequestValidationError {
	var issues []business.RequestValidationIssue

	if params.Code == "" {
		issues = append(issues, business.RequestValidationIssue{
			Code:    business.RequestValidationCodeRequired,
			Field:   "code",
			Message: business.ErrEmpty.Error(),
		})
	}

	if !params.DiscountType.Valid() {
		issues = append(issues, business.RequestValidationIssue{
			Code:    business.RequestValidationCodeInvalidValue,
			Field:   "discount_type",
			Message: business.ErrVoucherInvalidDiscountType.Error(),
		})
	}

	if params.DiscountValue <= 0 || (params.DiscountType == primitive.DiscountTypePercent && params.DiscountValue > 100) {
		issues = append(issues, business.RequestValidationIssue{
			Code:    business.RequestValidationCodeInvalidValue,
			Field:   "discount_value",
			Message: business.ErrVoucherInvalidDiscountValue.Error(),
		})
	}

	if params.MaxUses <= 0 {
		issues = append(issues, business.RequestValidationIssue{
			Code:    business.RequestValidationCodeRequired,
			Field:   "max_uses",
			Message: business.ErrVoucherInvalidMaxUses.Error(),
		})
	}

	if !params.ExpiresAt.After(time.Now()) {
		issues = append(issues, business.RequestValidationIssue{
			Code:    business.RequestValidationCodeMustBeFuture,
			Field:   "expires_at",
			Message: business.ErrVoucherExpiresAtPast.Error(),
		})
	}

	if params.MinTransactionAmount < 0 {
		issues = append(issues, business.RequestValidationIssue{
			Code:    business.RequestValidationCodeRequired,
			Field:   "min_transaction_amount",
			Message: business.ErrVoucherInvalidMinAmount.Error(),
		})
	}

	if len(issues) > 0 {
		return &business.RequestValidationError{Issues: issues}
	}

	return nil
}
