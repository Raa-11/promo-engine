package voucher_service_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"promo-engine/business"
	"promo-engine/primitive"
)

func TestClaimVoucher_HappyPath(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "HAPPY", 10, primitive.DiscountTypeFlat, 10000, 0)

	claim, err := svc.ClaimVoucher(ctx, "HAPPY", "user-1")

	require.NoError(t, err)
	assert.Equal(t, "user-1", claim.UserID)
	assert.Equal(t, primitive.ClaimStatusClaimed, claim.Status)
	assert.False(t, claim.OriginalAmount.Valid)
}

func TestClaimVoucher_VoucherNotFound(t *testing.T) {
	truncate(t)
	svc := newService(t)

	_, err := svc.ClaimVoucher(context.Background(), "NOTEXIST", "user-1")

	assert.ErrorIs(t, err, business.ErrVoucherCodeNotFound)
}

func TestClaimVoucher_VoucherExpired(t *testing.T) {
	truncate(t)
	svc := newService(t)

	createExpiredVoucher(t, svc, "EXPIRED")

	_, err := svc.ClaimVoucher(context.Background(), "EXPIRED", "user-1")

	assert.ErrorIs(t, err, business.ErrVoucherExpired)
}

func TestClaimVoucher_MaxUsesReached(t *testing.T) {
	truncate(t)
	svc := newService(t)

	createFullVoucher(t, svc, "FULL")

	_, err := svc.ClaimVoucher(context.Background(), "FULL", "user-1")

	assert.ErrorIs(t, err, business.ErrMaxUsesReached)
}

func TestClaimVoucher_ValidationError_EmptyCode(t *testing.T) {
	svc := newService(t)

	_, err := svc.ClaimVoucher(context.Background(), "", "user-1")

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestClaimVoucher_ValidationError_EmptyUserID(t *testing.T) {
	svc := newService(t)

	_, err := svc.ClaimVoucher(context.Background(), "CODE", "")

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestClaimVoucher_AlreadyClaimed(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "ONCE", 10, primitive.DiscountTypeFlat, 10000, 0)

	_, err := svc.ClaimVoucher(ctx, "ONCE", "user-1")
	require.NoError(t, err)

	_, err = svc.ClaimVoucher(ctx, "ONCE", "user-1")

	assert.ErrorIs(t, err, business.ErrAlreadyClaimed)
}

func TestClaimVoucher_Concurrent(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "RACE", 1, primitive.DiscountTypeFlat, 10000, 0)

	const goroutines = 20
	var wg sync.WaitGroup
	var mu sync.Mutex
	var successCount, failCount int

	start := make(chan struct{})

	for i := range goroutines {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, err := svc.ClaimVoucher(ctx, "RACE", fmt.Sprintf("user-%d", i))
			mu.Lock()
			if err == nil {
				successCount++
			} else {
				failCount++
			}
			mu.Unlock()
		}(i)
	}

	close(start)
	wg.Wait()

	assert.Equal(t, 1, successCount, "exactly 1 goroutine should succeed")
	assert.Equal(t, goroutines-1, failCount, "remaining goroutines should fail")
}
