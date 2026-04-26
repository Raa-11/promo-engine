package voucher_service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"promo-engine/primitive"
)

func TestGetSummary_HappyPath(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "SUM1", 10, primitive.DiscountTypeFlat, 10000, 0)
	createVoucher(t, svc, "SUM2", 10, primitive.DiscountTypePercent, 20, 0)

	_, err := svc.ClaimVoucher(ctx, "SUM1", "user-1")
	require.NoError(t, err)
	_, err = svc.ClaimVoucher(ctx, "SUM1", "user-2")
	require.NoError(t, err)
	_, err = svc.RedeemVoucher(ctx, "SUM1", "user-1", 100000)
	require.NoError(t, err)

	_, err = svc.ClaimVoucher(ctx, "SUM2", "user-1")
	require.NoError(t, err)

	summaries, err := svc.GetSummary(ctx)

	require.NoError(t, err)
	require.Len(t, summaries, 2)

	sum1 := summaries[0]
	assert.Equal(t, "SUM1", sum1.Code)
	assert.Equal(t, int64(2), sum1.TotalClaims)
	assert.Equal(t, int64(1), sum1.TotalRedemptions)
	assert.Equal(t, 10000.0, sum1.TotalDiscountGranted)
	assert.Equal(t, 100000.0, sum1.AvgTransactionAmount)

	sum2 := summaries[1]
	assert.Equal(t, "SUM2", sum2.Code)
	assert.Equal(t, int64(1), sum2.TotalClaims)
	assert.Equal(t, int64(0), sum2.TotalRedemptions)
	assert.Equal(t, 0.0, sum2.TotalDiscountGranted)
}

func TestGetSummary_NoVouchers(t *testing.T) {
	truncate(t)
	svc := newService(t)

	summaries, err := svc.GetSummary(context.Background())

	require.NoError(t, err)
	assert.Empty(t, summaries)
}
