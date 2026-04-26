package transaction_manager

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"promo-engine/repository"
)

const (
	pgSerializationFailure = "40001"
	defaultMaxRetries      = 3
)

type txManager struct {
	pool       *pgxpool.Pool
	maxRetries int
}

func New(pool *pgxpool.Pool) repository.TxManager {
	return &txManager{
		pool:       pool,
		maxRetries: defaultMaxRetries,
	}
}

func (m *txManager) WithTx(ctx context.Context, opts pgx.TxOptions, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(repository.TxKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}

	for attempt := range m.maxRetries {
		err := m.execTx(ctx, opts, fn)
		if err == nil {
			return nil
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgSerializationFailure {
			if attempt == m.maxRetries-1 {
				return fmt.Errorf("transaction failed after %d attempts: %w", m.maxRetries, err)
			}
			continue
		}

		return err
	}

	return nil
}

func (m *txManager) execTx(ctx context.Context, opts pgx.TxOptions, fn func(ctx context.Context) error) error {
	tx, err := m.pool.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := fn(context.WithValue(ctx, repository.TxKey{}, tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (m *txManager) GetConn(ctx context.Context) pgx.Tx {
	if tx, ok := ctx.Value(repository.TxKey{}).(pgx.Tx); ok {
		return tx
	}
	return nil
}
