package voucher_service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"promo-engine/business"
	"promo-engine/primitive"
)

func TestListClaims_HappyPath(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "LIST", 10, primitive.DiscountTypeFlat, 10000, 0)
	_, err := svc.ClaimVoucher(ctx, "LIST", "user-1")
	require.NoError(t, err)
	_, err = svc.ClaimVoucher(ctx, "LIST", "user-2")
	require.NoError(t, err)
	_, err = svc.ClaimVoucher(ctx, "LIST", "user-3")
	require.NoError(t, err)

	claims, total, err := svc.ListClaims(ctx, "LIST", business.ClaimFilter{Page: 1, Limit: 10})

	require.NoError(t, err)
	assert.Equal(t, 3, total)
	assert.Len(t, claims, 3)
}

func TestListClaims_Pagination(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "PAGE", 10, primitive.DiscountTypeFlat, 10000, 0)
	for i := range 5 {
		_, err := svc.ClaimVoucher(ctx, "PAGE", "user-"+string(rune('A'+i)))
		require.NoError(t, err)
	}

	claims, total, err := svc.ListClaims(ctx, "PAGE", business.ClaimFilter{Page: 1, Limit: 2})

	require.NoError(t, err)
	assert.Equal(t, 5, total)
	assert.Len(t, claims, 2)
}

func TestListClaims_FilterByStatus(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "STATUS", 10, primitive.DiscountTypeFlat, 10000, 0)
	_, err := svc.ClaimVoucher(ctx, "STATUS", "user-1")
	require.NoError(t, err)
	_, err = svc.ClaimVoucher(ctx, "STATUS", "user-2")
	require.NoError(t, err)

	_, err = svc.RedeemVoucher(ctx, "STATUS", "user-1", 100000)
	require.NoError(t, err)

	redeemed := string(primitive.ClaimStatusRedeemed)
	claimed := string(primitive.ClaimStatusClaimed)

	redeemedClaims, _, err := svc.ListClaims(ctx, "STATUS", business.ClaimFilter{Status: &redeemed, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Len(t, redeemedClaims, 1)

	claimedClaims, _, err := svc.ListClaims(ctx, "STATUS", business.ClaimFilter{Status: &claimed, Page: 1, Limit: 10})
	require.NoError(t, err)
	assert.Len(t, claimedClaims, 1)
}

func TestListClaims_Empty(t *testing.T) {
	truncate(t)
	svc := newService(t)
	ctx := context.Background()

	createVoucher(t, svc, "EMPTY", 10, primitive.DiscountTypeFlat, 10000, 0)

	claims, total, err := svc.ListClaims(ctx, "EMPTY", business.ClaimFilter{Page: 1, Limit: 10})

	require.NoError(t, err)
	assert.Equal(t, 0, total)
	assert.Empty(t, claims)
}
