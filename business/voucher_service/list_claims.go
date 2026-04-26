package voucher_service

import (
	"context"

	"promo-engine/repository"
)

func (s *voucherService) ListClaims(ctx context.Context, code string, filter repository.ClaimFilter) ([]repository.Claim, int, error) {
	return s.claimRepo.ListByVoucher(ctx, code, filter)
}
