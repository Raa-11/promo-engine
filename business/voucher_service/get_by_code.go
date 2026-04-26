package voucher_service

import (
	"context"
	"errors"

	"promo-engine/business"
	"promo-engine/repository"
)

func (s *voucherService) GetVoucher(ctx context.Context, code string) (*repository.Voucher, error) {
	if code == "" {
		return nil, &business.RequestValidationError{Issues: []business.RequestValidationIssue{
			{
				Code:    business.RequestValidationCodeRequired,
				Field:   "code",
				Message: business.ErrEmpty.Error(),
			},
		}}
	}

	voucher, err := s.voucherRepo.GetByCode(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, business.ErrVoucherCodeNotFound
		}
		return nil, err
	}

	return voucher, nil
}
