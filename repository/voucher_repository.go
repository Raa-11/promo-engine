package repository

import (
	"context"
	"time"

	"promo-engine/primitive"

	"github.com/guregu/null/v6"
)

type VoucherRepository interface {
	Create(ctx context.Context, voucher Voucher) (*Voucher, error)
	GetByCode(ctx context.Context, code string) (*Voucher, error)
	AtomicIncrementClaim(ctx context.Context, code string) (int64, error)
}

type Voucher struct {
	ID                   int64                  `db:"id"`
	Code                 string                 `db:"code"`
	CreatedAt            time.Time              `db:"created_at"`
	DiscountType         primitive.DiscountType `db:"discount_type"`
	DiscountValue        float64                `db:"discount_value"`
	MaxUses              int                    `db:"max_uses"`
	ClaimCount           int                    `db:"claim_count"`
	ExpiresAt            time.Time              `db:"expires_at"`
	MinTransactionAmount float64                `db:"min_transaction_amount"`
	Remaining            null.Int               `db:"remaining"`
}

type VoucherSummary struct {
	Code                 string  `db:"code"`
	TotalClaims          int64   `db:"total_claims"`
	TotalRedemptions     int64   `db:"total_redemptions"`
	TotalDiscountGranted float64 `db:"total_discount_granted"`
	AvgTransactionAmount float64 `db:"avg_transaction_amount"`
}
