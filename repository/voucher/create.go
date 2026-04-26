package voucher

import (
	"context"
	"errors"
	"fmt"

	"promo-engine/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const pgUniqueViolation = "23505"

func (r *Repository) Create(ctx context.Context, voucher repository.Voucher) (*repository.Voucher, error) {
	const query = `
		INSERT INTO vouchers (code, discount_type, discount_value, max_uses, expires_at, min_transaction_amount)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, code, discount_type, discount_value, max_uses, claim_count, expires_at, min_transaction_amount, created_at,
		          (max_uses - claim_count) AS remaining
	`

	rows, err := r.conn(ctx).Query(ctx, query,
		voucher.Code,
		voucher.DiscountType,
		voucher.DiscountValue,
		voucher.MaxUses,
		voucher.ExpiresAt,
		voucher.MinTransactionAmount,
	)
	if err != nil {
		return nil, fmt.Errorf("create voucher: %w", err)
	}
	defer rows.Close()

	result, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[repository.Voucher])
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return nil, repository.ErrConflict
		}
		return nil, fmt.Errorf("create voucher: %w", err)
	}

	return &result, nil
}
