package voucher

import (
	"context"

	"promo-engine/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) conn(ctx context.Context) repository.DBTX {
	if tx, ok := ctx.Value(repository.TxKey{}).(repository.DBTX); ok {
		return tx
	}
	return r.db
}
