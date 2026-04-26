package voucher_service

import (
	"promo-engine/business"
	"promo-engine/repository"
)

type voucherService struct {
	voucherRepo repository.VoucherRepository
	claimRepo   repository.ClaimRepository
	txManager   repository.TxManager
}

func New(
	voucherRepo repository.VoucherRepository,
	claimRepo repository.ClaimRepository,
	txManager repository.TxManager,
) business.VoucherService {
	return &voucherService{
		voucherRepo: voucherRepo,
		claimRepo:   claimRepo,
		txManager:   txManager,
	}
}
