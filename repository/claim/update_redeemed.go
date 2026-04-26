package claim

import (
	"context"
	"fmt"

	"promo-engine/repository"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) UpdateRedeemed(ctx context.Context, id int64, params repository.RedeemParams) (*repository.Claim, error) {
	const query = `
		UPDATE claims
		SET    status           = 'REDEEMED',
		       original_amount  = $1,
		       discount_applied = $2,
		       final_amount     = $3,
		       redeemed_at      = NOW()
		WHERE  id = $4
		RETURNING id, voucher_id, user_id, status, original_amount, discount_applied, final_amount, claimed_at, redeemed_at
	`

	rows, err := r.conn(ctx).Query(ctx, query,
		params.OriginalAmount,
		params.DiscountApplied,
		params.FinalAmount,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("update redeemed: %w", err)
	}
	defer rows.Close()

	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[repository.Claim])
	if err != nil {
		return nil, fmt.Errorf("update redeemed: %w", err)
	}

	return &result, nil
}
