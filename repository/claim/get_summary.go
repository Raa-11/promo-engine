package claim

import (
	"context"
	"fmt"

	"promo-engine/repository"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) Summary(ctx context.Context) ([]repository.VoucherSummary, error) {
	const query = `
		SELECT
		    v.code,
		    COUNT(c.id)                                                               AS total_claims,
		    COUNT(c.id) FILTER (WHERE c.status = 'REDEEMED')                         AS total_redemptions,
		    COALESCE(SUM(c.discount_applied), 0)                                      AS total_discount_granted,
		    COALESCE(AVG(c.original_amount) FILTER (WHERE c.status = 'REDEEMED'), 0) AS avg_transaction_amount
		FROM  vouchers v
		LEFT  JOIN claims c ON c.voucher_id = v.id
		GROUP BY v.id, v.code
		ORDER BY v.code
	`

	rows, err := r.conn(ctx).Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("summary: %w", err)
	}
	defer rows.Close()

	result, err := pgx.CollectRows(rows, pgx.RowToStructByName[repository.VoucherSummary])
	if err != nil {
		return nil, fmt.Errorf("summary: %w", err)
	}

	return result, nil
}
