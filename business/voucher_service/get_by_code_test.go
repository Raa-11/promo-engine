package voucher_service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"promo-engine/business"
	"promo-engine/primitive"
)

func TestGetVoucher_HappyPath(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "GETVOUCHER", 10, primitive.DiscountTypeFlat, 10000, 50000)

	voucher, err := svc.GetVoucher(ctx, "GETVOUCHER")

	require.NoError(t, err)
	assert.Equal(t, "GETVOUCHER", voucher.Code)
	assert.Equal(t, 10, voucher.MaxUses)
	assert.Equal(t, 0, voucher.ClaimCount)
	assert.True(t, voucher.Remaining.Valid)
	assert.Equal(t, int64(10), voucher.Remaining.Int64)
}

func TestGetVoucher_RemainingDecreasesAfterClaim(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "REMAINING", 5, primitive.DiscountTypeFlat, 10000, 0)
	_, err := svc.ClaimVoucher(ctx, "REMAINING", "user-1")
	require.NoError(t, err)

	voucher, err := svc.GetVoucher(ctx, "REMAINING")

	require.NoError(t, err)
	assert.Equal(t, int64(4), voucher.Remaining.Int64)
}

func TestGetVoucher_NotFound(t *testing.T) {
	truncate(t)
	svc := newService(t)

	_, err := svc.GetVoucher(context.Background(), "NOTEXIST")

	assert.ErrorIs(t, err, business.ErrVoucherCodeNotFound)
}

func TestGetVoucher_ValidationError_EmptyCode(t *testing.T) {
	svc := newService(t)

	_, err := svc.GetVoucher(context.Background(), "")

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}
