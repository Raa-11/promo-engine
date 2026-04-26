package voucher_service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"promo-engine/business"
	"promo-engine/primitive"
)

func TestRedeemVoucher_ValidationError_EmptyCode(t *testing.T) {
	svc := newService(t)

	_, err := svc.RedeemVoucher(context.Background(), "", "user-1", 100000)

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestRedeemVoucher_ValidationError_EmptyUserID(t *testing.T) {
	svc := newService(t)

	_, err := svc.RedeemVoucher(context.Background(), "CODE", "", 100000)

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestRedeemVoucher_ValidationError_ZeroAmount(t *testing.T) {
	svc := newService(t)

	_, err := svc.RedeemVoucher(context.Background(), "CODE", "user-1", 0)

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestRedeemVoucher_ValidationError_NegativeAmount(t *testing.T) {
	svc := newService(t)

	_, err := svc.RedeemVoucher(context.Background(), "CODE", "user-1", -1000)

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestRedeemVoucher_HappyPath_Flat(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "FLAT10K", 10, primitive.DiscountTypeFlat, 10000, 50000)
	_, err := svc.ClaimVoucher(ctx, "FLAT10K", "user-1")
	require.NoError(t, err)

	result, err := svc.RedeemVoucher(ctx, "FLAT10K", "user-1", 100000)

	require.NoError(t, err)
	assert.Equal(t, 100000.0, result.OriginalAmount)
	assert.Equal(t, 10000.0, result.DiscountApplied)
	assert.Equal(t, 90000.0, result.FinalAmount)
}

func TestRedeemVoucher_HappyPath_Percent(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "PCT10", 10, primitive.DiscountTypePercent, 10, 0)
	_, err := svc.ClaimVoucher(ctx, "PCT10", "user-1")
	require.NoError(t, err)

	result, err := svc.RedeemVoucher(ctx, "PCT10", "user-1", 200000)

	require.NoError(t, err)
	assert.Equal(t, 200000.0, result.OriginalAmount)
	assert.Equal(t, 20000.0, result.DiscountApplied)
	assert.Equal(t, 180000.0, result.FinalAmount)
}

func TestRedeemVoucher_AlreadyRedeemed(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "REDEEMED", 10, primitive.DiscountTypeFlat, 10000, 0)
	_, err := svc.ClaimVoucher(ctx, "REDEEMED", "user-1")
	require.NoError(t, err)

	_, err = svc.RedeemVoucher(ctx, "REDEEMED", "user-1", 100000)
	require.NoError(t, err)

	_, err = svc.RedeemVoucher(ctx, "REDEEMED", "user-1", 100000)
	assert.ErrorIs(t, err, business.ErrAlreadyRedeemed)
}

func TestRedeemVoucher_BelowMinAmount(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "MINAMT", 10, primitive.DiscountTypeFlat, 10000, 100000)
	_, err := svc.ClaimVoucher(ctx, "MINAMT", "user-1")
	require.NoError(t, err)

	_, err = svc.RedeemVoucher(ctx, "MINAMT", "user-1", 50000)

	assert.ErrorIs(t, err, business.ErrBelowMinAmount)
}

func TestRedeemVoucher_ClaimNotFound(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "NOCLAIM", 10, primitive.DiscountTypeFlat, 10000, 0)

	_, err := svc.RedeemVoucher(ctx, "NOCLAIM", "ghost-user", 100000)

	assert.ErrorIs(t, err, business.ErrClaimNotFound)
}

func TestRedeemVoucher_FlatDiscount_CapAtAmount(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "CAPFLAT", 10, primitive.DiscountTypeFlat, 50000, 0)
	_, err := svc.ClaimVoucher(ctx, "CAPFLAT", "user-1")
	require.NoError(t, err)

	result, err := svc.RedeemVoucher(ctx, "CAPFLAT", "user-1", 30000)

	require.NoError(t, err)
	assert.Equal(t, 30000.0, result.DiscountApplied)
	assert.Equal(t, 0.0, result.FinalAmount)
}
