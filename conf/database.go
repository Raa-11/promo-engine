package conf

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewDatabasePool(ctx context.Context, connStr string, maxConn, minConn int32, maxConnLifetime int) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET TIME ZONE 'UTC'")
		return err
	}

	if maxConn > 0 {
		poolConfig.MaxConns = maxConn
	}
	if minConn > 0 {
		poolConfig.MinConns = minConn
	}
	if maxConnLifetime > 0 {
		poolConfig.MaxConnLifetime = time.Duration(maxConnLifetime) * time.Second
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}

func DatabaseMigrate(connStr, migrationsPath, mode string, version int) error {
	if !strings.HasPrefix(migrationsPath, "file://") {
		migrationsPath = "file://" + migrationsPath
	}

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return err
	}

	defer db.Close()

	driver, err := migratepgx.WithInstance(db, &migratepgx.Config{})
	if err != nil {
		return err
	}

	m, err := migrate.NewWithDatabaseInstance(
		migrationsPath,
		"postgres",
		driver,
	)
	if err != nil {
		return err
	}

	if mode == "down" {
		if version == 0 {
			if err := m.Down(); err != nil && err != migrate.ErrNoChange {
				return err
			}
		} else {
			if err := m.Migrate(uint(version)); err != nil && err != migrate.ErrNoChange {
				return err
			}
		}
	} else {
		if version == 0 {
			if err := m.Up(); err != nil && err != migrate.ErrNoChange {
				return err
			}
		} else {
			if err := m.Migrate(uint(version)); err != nil && err != migrate.ErrNoChange {
				return err
			}
		}
	}

	return nil
}
