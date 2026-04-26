package voucher

import (
	"context"
	"errors"
	"fmt"

	"promo-engine/repository"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) GetByCode(ctx context.Context, code string) (*repository.Voucher, error) {
	const query = `
		SELECT id, code, discount_type, discount_value, max_uses, claim_count,
		       expires_at, min_transaction_amount, created_at,
		       (max_uses - claim_count) AS remaining
		FROM   vouchers
		WHERE  code = $1
	`

	rows, err := r.conn(ctx).Query(ctx, query, code)
	if err != nil {
		return nil, fmt.Errorf("get voucher by code: %w", err)
	}
	defer rows.Close()

	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[repository.Voucher])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get voucher by code: %w", err)
	}

	return &result, nil
}
