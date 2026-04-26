package voucher_service

import (
	"context"
	"errors"

	"promo-engine/business"
	"promo-engine/repository"

	"github.com/jackc/pgx/v5"
)

func (s *voucherService) ClaimVoucher(ctx context.Context, code, userID string) (*repository.Claim, error) {

	if err := validateClaimVoucher(code, userID); err != nil {
		return nil, err
	}

	var claim *repository.Claim

	err := s.txManager.WithTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(ctx context.Context) error {
		voucherID, err := s.voucherRepo.AtomicIncrementClaim(ctx, code)
		if err != nil {
			switch {
			case errors.Is(err, repository.ErrNotFound):
				return business.ErrVoucherCodeNotFound
			case errors.Is(err, repository.ErrExpired):
				return business.ErrVoucherExpired
			case errors.Is(err, repository.ErrLimitReached):
				return business.ErrMaxUsesReached
			}
			return err
		}

		claim, err = s.claimRepo.Create(ctx, repository.Claim{
				VoucherID: voucherID,
				UserID:    userID,
			})
		if err != nil {
			if errors.Is(err, repository.ErrConflict) {
				return business.ErrAlreadyClaimed
			}
			return err
		}
		return nil
	})

	return claim, err
}

func validateClaimVoucher(code, userID string) *business.RequestValidationError {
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

	if len(issues) > 0 {
		return &business.RequestValidationError{Issues: issues}
	}

	return nil
}
