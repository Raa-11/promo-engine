package repository

import (
	"context"
	"time"

	"promo-engine/primitive"

	"github.com/guregu/null/v6"
)

type ClaimRepository interface {
	Create(ctx context.Context, claim Claim) (*Claim, error)
	FindByVoucherAndUser(ctx context.Context, code, userID string) (*ClaimWithVoucher, error)
	UpdateRedeemed(ctx context.Context, id int64, params RedeemParams) (*Claim, error)
	ListByVoucher(ctx context.Context, code string, filter ClaimFilter) ([]Claim, int, error)
	Summary(ctx context.Context) ([]VoucherSummary, error)
}

type RedeemParams struct {
	OriginalAmount  float64
	DiscountApplied float64
	FinalAmount     float64
}

type ClaimFilter struct {
	Status *string
	Page   int
	Limit  int
}

type Claim struct {
	ID              int64                 `db:"id"`
	VoucherID       int64                 `db:"voucher_id"`
	UserID          string                `db:"user_id"`
	Status          primitive.ClaimStatus `db:"status"`
	OriginalAmount  null.Float            `db:"original_amount"`
	DiscountApplied null.Float            `db:"discount_applied"`
	FinalAmount     null.Float            `db:"final_amount"`
	ClaimedAt       time.Time             `db:"claimed_at"`
	RedeemedAt      null.Time             `db:"redeemed_at"`
}

type ClaimWithVoucher struct {
	ID                   int64                  `db:"id"`
	VoucherID            int64                  `db:"voucher_id"`
	UserID               string                 `db:"user_id"`
	Status               primitive.ClaimStatus  `db:"status"`
	OriginalAmount       null.Float             `db:"original_amount"`
	DiscountApplied      null.Float             `db:"discount_applied"`
	FinalAmount          null.Float             `db:"final_amount"`
	ClaimedAt            time.Time              `db:"claimed_at"`
	RedeemedAt           null.Time              `db:"redeemed_at"`
	DiscountType         primitive.DiscountType `db:"discount_type"`
	DiscountValue        float64                `db:"discount_value"`
	MinTransactionAmount float64                `db:"min_transaction_amount"`
}
