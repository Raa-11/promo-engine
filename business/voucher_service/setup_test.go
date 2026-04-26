package voucher_service_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"promo-engine/business"
	"promo-engine/business/voucher_service"
	"promo-engine/primitive"
	claimRepo "promo-engine/repository/claim"
	"promo-engine/repository/transaction_manager"
	voucherRepo "promo-engine/repository/voucher"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()

	pgContainer, err := tcpostgres.Run(ctx,
		"postgres:17-alpine",
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		tcpostgres.WithSQLDriver("pgx"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "start postgres container: %v\n", err)
		os.Exit(1)
	}
	defer pgContainer.Terminate(ctx)

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Fprintf(os.Stderr, "get connection string: %v\n", err)
		os.Exit(1)
	}

	testPool, err = pgxpool.New(ctx, connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create pool: %v\n", err)
		os.Exit(1)
	}
	defer testPool.Close()

	if err := runMigrations(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "run migrations: %v\n", err)
		os.Exit(1)
	}

	os.Exit(m.Run())
}

func newService(t *testing.T) business.VoucherService {
	t.Helper()
	return voucher_service.New(
		voucherRepo.New(testPool),
		claimRepo.New(testPool),
		transaction_manager.New(testPool),
	)
}

func truncate(t *testing.T) {
	t.Helper()
	_, err := testPool.Exec(context.Background(),
		"TRUNCATE claims, vouchers RESTART IDENTITY CASCADE",
	)
	require.NoError(t, err)
}

func createVoucher(t *testing.T, svc business.VoucherService, code string, maxUses int, discountType primitive.DiscountType, discountValue, minAmount float64) {
	t.Helper()
	_, err := svc.CreateVoucher(context.Background(), business.CreateVoucherParams{
		Code:                 code,
		DiscountType:         discountType,
		DiscountValue:        discountValue,
		MaxUses:              maxUses,
		ExpiresAt:            time.Now().Add(24 * time.Hour),
		MinTransactionAmount: minAmount,
	})
	require.NoError(t, err)
}

func createExpiredVoucher(t *testing.T, svc business.VoucherService, code string) {
	t.Helper()
	_, err := testPool.Exec(context.Background(), `
		INSERT INTO vouchers (code, discount_type, discount_value, max_uses, expires_at, min_transaction_amount)
		VALUES ($1, 'flat', 10000, 100, NOW() - INTERVAL '1 hour', 0)
	`, code)
	require.NoError(t, err)
}

func createFullVoucher(t *testing.T, svc business.VoucherService, code string) {
	t.Helper()
	_, err := testPool.Exec(context.Background(), `
		INSERT INTO vouchers (code, discount_type, discount_value, max_uses, claim_count, expires_at, min_transaction_amount)
		VALUES ($1, 'flat', 10000, 1, 1, NOW() + INTERVAL '1 day', 0)
	`, code)
	require.NoError(t, err)
}

func runMigrations(ctx context.Context) error {
	_, thisFile, _, _ := runtime.Caller(0)
	migrationsDir := filepath.Join(filepath.Dir(thisFile), "..", "..", "migrations")

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".up.sql") {
			files = append(files, filepath.Join(migrationsDir, e.Name()))
		}
	}
	sort.Strings(files)

	for _, f := range files {
		sql, err := os.ReadFile(f)
		if err != nil {
			return fmt.Errorf("read %s: %w", f, err)
		}
		if _, err := testPool.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("exec %s: %w", f, err)
		}
	}
	return nil
}
