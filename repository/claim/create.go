package claim

import (
	"context"
	"fmt"

	"promo-engine/repository"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) Create(ctx context.Context, claim repository.Claim) (*repository.Claim, error) {
	const query = `
		INSERT INTO claims (voucher_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT (voucher_id, user_id) DO NOTHING
		RETURNING id, voucher_id, user_id, status,
		          original_amount, discount_applied, final_amount,
		          claimed_at, redeemed_at
	`

	rows, err := r.conn(ctx).Query(ctx, query, claim.VoucherID, claim.UserID)
	if err != nil {
		return nil, fmt.Errorf("create claim: %w", err)
	}
	defer rows.Close()

	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[repository.Claim])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, repository.ErrConflict
		}
		return nil, fmt.Errorf("create claim: %w", err)
	}

	return &result, nil
}
