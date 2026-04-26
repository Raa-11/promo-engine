package claim

import (
	"context"
	"errors"
	"fmt"

	"promo-engine/repository"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) FindByVoucherAndUser(ctx context.Context, code, userID string) (*repository.ClaimWithVoucher, error) {
	const query = `
		SELECT c.id, c.voucher_id, c.user_id, c.status,
		       c.original_amount, c.discount_applied, c.final_amount,
		       c.claimed_at, c.redeemed_at,
		       v.discount_type, v.discount_value, v.min_transaction_amount
		FROM   claims c
		JOIN   vouchers v ON c.voucher_id = v.id
		WHERE  v.code    = $1
		  AND  c.user_id = $2
		FOR UPDATE
	`

	rows, err := r.conn(ctx).Query(ctx, query, code, userID)
	if err != nil {
		return nil, fmt.Errorf("find by voucher and user: %w", err)
	}
	defer rows.Close()

	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[repository.ClaimWithVoucher])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("find by voucher and user: %w", err)
	}

	return &result, nil
}
