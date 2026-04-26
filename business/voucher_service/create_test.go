package voucher_service_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"promo-engine/business"
	"promo-engine/primitive"
)

func TestCreateVoucher_HappyPath_Flat(t *testing.T) {
	truncate(t)
	svc := newService(t)

	voucher, err := svc.CreateVoucher(context.Background(), business.CreateVoucherParams{
		Code:                 "FLAT10K",
		DiscountType:         primitive.DiscountTypeFlat,
		DiscountValue:        10000,
		MaxUses:              100,
		ExpiresAt:            time.Now().Add(24 * time.Hour),
		MinTransactionAmount: 50000,
	})

	require.NoError(t, err)
	assert.Equal(t, "FLAT10K", voucher.Code)
	assert.Equal(t, primitive.DiscountTypeFlat, voucher.DiscountType)
	assert.Equal(t, 10000.0, voucher.DiscountValue)
	assert.Equal(t, 100, voucher.MaxUses)
	assert.Equal(t, 0, voucher.ClaimCount)
}

func TestCreateVoucher_HappyPath_Percent(t *testing.T) {
	truncate(t)
	svc := newService(t)

	voucher, err := svc.CreateVoucher(context.Background(), business.CreateVoucherParams{
		Code:                 "PCT10",
		DiscountType:         primitive.DiscountTypePercent,
		DiscountValue:        10,
		MaxUses:              50,
		ExpiresAt:            time.Now().Add(24 * time.Hour),
		MinTransactionAmount: 0,
	})

	require.NoError(t, err)
	assert.Equal(t, primitive.DiscountTypePercent, voucher.DiscountType)
}

func TestCreateVoucher_DuplicateCode(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	params := business.CreateVoucherParams{
		Code:          "DUPE",
		DiscountType:  primitive.DiscountTypeFlat,
		DiscountValue: 10000,
		MaxUses:       10,
		ExpiresAt:     time.Now().Add(24 * time.Hour),
	}

	_, err := svc.CreateVoucher(ctx, params)
	require.NoError(t, err)

	_, err = svc.CreateVoucher(ctx, params)
	assert.ErrorIs(t, err, business.ErrVoucherCodeAlreadyExists)
}

func TestCreateVoucher_ValidationError_EmptyCode(t *testing.T) {
	truncate(t)
	svc := newService(t)

	_, err := svc.CreateVoucher(context.Background(), business.CreateVoucherParams{
		Code:          "",
		DiscountType:  primitive.DiscountTypeFlat,
		DiscountValue: 10000,
		MaxUses:       10,
		ExpiresAt:     time.Now().Add(24 * time.Hour),
	})

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestCreateVoucher_ValidationError_InvalidDiscountType(t *testing.T) {
	truncate(t)
	svc := newService(t)

	_, err := svc.CreateVoucher(context.Background(), business.CreateVoucherParams{
		Code:          "CODE",
		DiscountType:  "invalid",
		DiscountValue: 10000,
		MaxUses:       10,
		ExpiresAt:     time.Now().Add(24 * time.Hour),
	})

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestCreateVoucher_ValidationError_PercentOver100(t *testing.T) {
	truncate(t)
	svc := newService(t)

	_, err := svc.CreateVoucher(context.Background(), business.CreateVoucherParams{
		Code:          "CODE",
		DiscountType:  primitive.DiscountTypePercent,
		DiscountValue: 101,
		MaxUses:       10,
		ExpiresAt:     time.Now().Add(24 * time.Hour),
	})

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestCreateVoucher_ValidationError_ExpiresAtPast(t *testing.T) {
	truncate(t)
	svc := newService(t)

	_, err := svc.CreateVoucher(context.Background(), business.CreateVoucherParams{
		Code:          "CODE",
		DiscountType:  primitive.DiscountTypeFlat,
		DiscountValue: 10000,
		MaxUses:       10,
		ExpiresAt:     time.Now().Add(-1 * time.Hour),
	})

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestCreateVoucher_ValidationError_NegativeMinAmount(t *testing.T) {
	truncate(t)
	svc := newService(t)

	_, err := svc.CreateVoucher(context.Background(), business.CreateVoucherParams{
		Code:                 "CODE",
		DiscountType:         primitive.DiscountTypeFlat,
		DiscountValue:        10000,
		MaxUses:              10,
		ExpiresAt:            time.Now().Add(24 * time.Hour),
		MinTransactionAmount: -1,
	})

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestCreateVoucher_ValidationError_ZeroMaxUses(t *testing.T) {
	truncate(t)
	svc := newService(t)

	_, err := svc.CreateVoucher(context.Background(), business.CreateVoucherParams{
		Code:          "CODE",
		DiscountType:  primitive.DiscountTypeFlat,
		DiscountValue: 10000,
		MaxUses:       0,
		ExpiresAt:     time.Now().Add(24 * time.Hour),
	})

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestCreateVoucher_ValidationError_ZeroDiscountValue(t *testing.T) {
	truncate(t)
	svc := newService(t)

	_, err := svc.CreateVoucher(context.Background(), business.CreateVoucherParams{
		Code:          "CODE",
		DiscountType:  primitive.DiscountTypeFlat,
		DiscountValue: 0,
		MaxUses:       10,
		ExpiresAt:     time.Now().Add(24 * time.Hour),
	})

	var valErr *business.RequestValidationError
	assert.ErrorAs(t, err, &valErr)
}

func TestCreateVoucher_ValidationError_MultipleFields(t *testing.T) {
	truncate(t)
	svc := newService(t)

	_, err := svc.CreateVoucher(context.Background(), business.CreateVoucherParams{
		Code:          "",
		DiscountType:  "invalid",
		DiscountValue: 0,
		MaxUses:       0,
		ExpiresAt:     time.Now().Add(-1 * time.Hour),
	})

	var valErr *business.RequestValidationError
	require.ErrorAs(t, err, &valErr)
	assert.Greater(t, len(valErr.Issues), 1, "should collect multiple validation issues")
}
