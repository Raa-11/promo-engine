package claim

import (
	"context"
	"fmt"

	"promo-engine/repository"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) ListByVoucher(ctx context.Context, code string, filter repository.ClaimFilter) ([]repository.Claim, int, error) {
	const dataQuery = `
		SELECT c.id, c.voucher_id, c.user_id, c.status,
		       c.original_amount, c.discount_applied, c.final_amount,
		       c.claimed_at, c.redeemed_at
		FROM   claims c
		JOIN   vouchers v ON c.voucher_id = v.id
		WHERE  v.code = $1
		  AND  ($2::text IS NULL OR c.status = $2::varchar)
		ORDER  BY c.claimed_at DESC
		LIMIT  $3 OFFSET $4
	`

	const countQuery = `
		SELECT COUNT(*)
		FROM   claims c
		JOIN   vouchers v ON c.voucher_id = v.id
		WHERE  v.code = $1
		  AND  ($2::text IS NULL OR c.status = $2::varchar)
	`

	offset := (filter.Page - 1) * filter.Limit

	rows, err := r.conn(ctx).Query(ctx, dataQuery, code, filter.Status, filter.Limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list by voucher: %w", err)
	}
	defer rows.Close()

	claims, err := pgx.CollectRows(rows, pgx.RowToStructByName[repository.Claim])
	if err != nil {
		return nil, 0, fmt.Errorf("list by voucher: %w", err)
	}

	var total int
	if err := r.conn(ctx).QueryRow(ctx, countQuery, code, filter.Status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("list by voucher count: %w", err)
	}

	return claims, total, nil
}
