package voucher_service

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"promo-engine/business"
	"promo-engine/primitive"
	"promo-engine/repository"
)

func (s *voucherService) RedeemVoucher(ctx context.Context, code, userID string, amount float64) (*business.RedeemResult, error) {
	if err := validateRedeemVoucher(code, userID, amount); err != nil {
		return nil, err
	}

	var result *business.RedeemResult
	err := s.txManager.WithTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(ctx context.Context) error {
		claim, err := s.claimRepo.FindByVoucherAndUser(ctx, code, userID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return business.ErrClaimNotFound
			}
			return err
		}

		amountDec := decimal.NewFromFloat(amount)

		if claim.Status == primitive.ClaimStatusRedeemed {
			return business.ErrAlreadyRedeemed
		}

		if amountDec.LessThan(decimal.NewFromFloat(claim.MinTransactionAmount)) {
			return business.ErrBelowMinAmount
		}

		discountApplied, finalAmount := calculateDiscount(claim.DiscountType, claim.DiscountValue, amountDec)

		_, err = s.claimRepo.UpdateRedeemed(ctx, claim.ID, repository.RedeemParams{
			OriginalAmount:  amount,
			DiscountApplied: discountApplied,
			FinalAmount:     finalAmount,
		})
		if err != nil {
			return err
		}

		result = &business.RedeemResult{
			OriginalAmount:  amount,
			DiscountApplied: discountApplied,
			FinalAmount:     finalAmount,
		}
		return nil
	})
	return result, err
}

func validateRedeemVoucher(code, userID string, amount float64) *business.RequestValidationError {
	var issues []business.RequestValidationIssue

	if code == "" {
		issues = append(issues, business.RequestValidationIssue{
			Code:    business.RequestValidationCodeRequired,
			Field:   "code",
			Message: business.ErrEmpty.Error(),
		})
	}

	if userID == "" {
		issues = append(issues, business.RequestValidationIssue{
			Code:    business.RequestValidationCodeRequired,
			Field:   "user_id",
			Message: business.ErrEmpty.Error(),
		})
	}

	if amount <= 0 {
		issues = append(issues, business.RequestValidationIssue{
			Code:    business.RequestValidationCodeInvalidValue,
			Field:   "transaction_amount",
			Message: "must be greater than 0",
		})
	}

	if len(issues) > 0 {
		return &business.RequestValidationError{Issues: issues}
	}

	return nil
}

func calculateDiscount(discountType primitive.DiscountType, discountValue float64, amount decimal.Decimal) (float64, float64) {
	discountValueDec := decimal.NewFromFloat(discountValue)

	var discountApplied decimal.Decimal
	switch discountType {
	case primitive.DiscountTypeFlat:
		discountApplied = decimal.Min(discountValueDec, amount)
	case primitive.DiscountTypePercent:
		discountApplied = amount.Mul(discountValueDec).Div(decimal.NewFromInt(100))
	}

	finalAmount := amount.Sub(discountApplied)

	discountAppliedF, _ := discountApplied.Float64()
	finalAmountF, _ := finalAmount.Float64()

	return discountAppliedF, finalAmountF
}
