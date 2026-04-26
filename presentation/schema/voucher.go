package schema

import (
	"time"

	"promo-engine/primitive"
)

type CreateVoucherRequest struct {
	Code                 string                 `json:"code"`
	DiscountType         primitive.DiscountType `json:"discount_type"`
	DiscountValue        float64                `json:"discount_value"`
	MaxUses              int                    `json:"max_uses"`
	ExpiresAt            time.Time              `json:"expires_at"`
	MinTransactionAmount float64                `json:"min_transaction_amount"`
}

type CreateVoucherResponse struct {
	Code                 string                 `json:"code"`
	DiscountType         primitive.DiscountType `json:"discount_type"`
	DiscountValue        float64                `json:"discount_value"`
	MaxUses              int                    `json:"max_uses"`
	ExpiresAt            time.Time              `json:"expires_at"`
	MinTransactionAmount float64                `json:"min_transaction_amount"`
}

type VoucherResponse struct {
	ID                   int64                  `json:"id"`
	Code                 string                 `json:"code"`
	DiscountType         primitive.DiscountType `json:"discount_type"`
	DiscountValue        float64                `json:"discount_value"`
	MaxUses              int                    `json:"max_uses"`
	ClaimCount           int                    `json:"claim_count"`
	ExpiresAt            time.Time              `json:"expires_at"`
	MinTransactionAmount float64                `json:"min_transaction_amount"`
	CreatedAt            time.Time              `json:"created_at"`
	Remaining            *int64                 `json:"remaining,omitempty"`
}

type ClaimVoucherRequest struct {
	UserID string `json:"user_id"`
}

type ClaimVoucherResponse struct {
	UserID string `json:"user_id"`
	Code   string `json:"code"`
	Status string `json:"status"`
}

type ClaimResponse struct {
	ID              int64      `json:"id"`
	VoucherID       int64      `json:"voucher_id"`
	UserID          string     `json:"user_id"`
	Status          string     `json:"status"`
	OriginalAmount  *float64   `json:"original_amount"`
	DiscountApplied *float64   `json:"discount_applied"`
	FinalAmount     *float64   `json:"final_amount"`
	ClaimedAt       time.Time  `json:"claimed_at"`
	RedeemedAt      *time.Time `json:"redeemed_at"`
}

type RedeemVoucherRequest struct {
	UserID            string  `json:"user_id"`
	TransactionAmount float64 `json:"transaction_amount"`
}

type RedeemResponse struct {
	OriginalAmount  float64 `json:"original_amount"`
	DiscountApplied float64 `json:"discount_applied"`
	FinalAmount     float64 `json:"final_amount"`
}

type PaginatedClaimsResponse struct {
	Data  []ClaimResponse `json:"data"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
	Total int             `json:"total"`
}

type VoucherSummaryResponse struct {
	Code                 string  `json:"code"`
	TotalClaims          int64   `json:"total_claims"`
	TotalRedemptions     int64   `json:"total_redemptions"`
	TotalDiscountGranted float64 `json:"total_discount_granted"`
	AvgTransactionAmount float64 `json:"avg_transaction_amount"`
}
