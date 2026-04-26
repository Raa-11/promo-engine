package voucher

import (
	"context"
	"fmt"
	"time"

	"promo-engine/repository"
)

func (r *Repository) AtomicIncrementClaim(ctx context.Context, code string) (int64, error) {
	const updateQuery = `
		UPDATE vouchers
		SET    claim_count = claim_count + 1
		WHERE  code        = $1
		  AND  claim_count < max_uses
		  AND  expires_at  > NOW()
		RETURNING id
	`

	var id int64
	err := r.conn(ctx).QueryRow(ctx, updateQuery, code).Scan(&id)
	if err == nil {
		return id, nil
	}

	const selectQuery = `
		SELECT claim_count, max_uses, expires_at FROM vouchers WHERE code = $1
	`

	var claimCount, maxUses int
	var expiresAt time.Time
	err = r.conn(ctx).QueryRow(ctx, selectQuery, code).Scan(&claimCount, &maxUses, &expiresAt)
	if err != nil {
		return 0, repository.ErrNotFound
	}

	if time.Now().After(expiresAt) {
		return 0, repository.ErrExpired
	}

	if claimCount >= maxUses {
		return 0, repository.ErrLimitReached
	}

	return 0, fmt.Errorf("atomic increment claim: unexpected state")
}
