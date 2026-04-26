package business

import (
	"context"
	"time"

	"promo-engine/primitive"
	"promo-engine/repository"
)

type ClaimFilter = repository.ClaimFilter

type VoucherService interface {
	CreateVoucher(ctx context.Context, params CreateVoucherParams) (*repository.Voucher, error)
	ClaimVoucher(ctx context.Context, code, userID string) (*repository.Claim, error)
	RedeemVoucher(ctx context.Context, code, userID string, amount float64) (*RedeemResult, error)
	GetVoucher(ctx context.Context, code string) (*repository.Voucher, error)
	ListClaims(ctx context.Context, code string, filter ClaimFilter) ([]repository.Claim, int, error)
	GetSummary(ctx context.Context) ([]repository.VoucherSummary, error)
}

type CreateVoucherParams struct {
	Code                 string
	DiscountType         primitive.DiscountType
	DiscountValue        float64
	MaxUses              int
	ExpiresAt            time.Time
	MinTransactionAmount float64
}

type RedeemResult struct {
	OriginalAmount  float64
	DiscountApplied float64
	FinalAmount     float64
}
