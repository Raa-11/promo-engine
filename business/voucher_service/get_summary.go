package voucher_service

import (
	"context"

	"promo-engine/repository"

	"github.com/jackc/pgx/v5"
)

func (s *voucherService) GetSummary(ctx context.Context) ([]repository.VoucherSummary, error) {
	var result []repository.VoucherSummary
	err := s.txManager.WithTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead}, func(ctx context.Context) error {
		var err error
		result, err = s.claimRepo.Summary(ctx)
		return err
	})
	return result, err
}
