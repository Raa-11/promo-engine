CREATE TABLE claims (
    id               BIGSERIAL       PRIMARY KEY,
    voucher_id       BIGINT          NOT NULL,
    user_id          VARCHAR(255)    NOT NULL,
    status           VARCHAR(20)     NOT NULL DEFAULT 'CLAIMED',
    original_amount  NUMERIC(15,4)   NULL,
    discount_applied NUMERIC(15,4)   NULL,
    final_amount     NUMERIC(15,4)   NULL,
    claimed_at       TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    redeemed_at      TIMESTAMPTZ     NULL,

    CONSTRAINT claims_voucher_fk
        FOREIGN KEY (voucher_id) REFERENCES vouchers(id) ON DELETE RESTRICT,
    CONSTRAINT claims_voucher_user_unique
        UNIQUE (voucher_id, user_id),
    CONSTRAINT check_claim_status
        CHECK (status IN ('CLAIMED', 'REDEEMED')),
    CONSTRAINT claims_redeem_fields_consistent CHECK (
        (
            status = 'REDEEMED'
            AND original_amount  IS NOT NULL
            AND discount_applied IS NOT NULL
            AND final_amount     IS NOT NULL
            AND redeemed_at      IS NOT NULL
        ) OR (
            status = 'CLAIMED'
            AND original_amount  IS NULL
            AND discount_applied IS NULL
            AND final_amount     IS NULL
            AND redeemed_at      IS NULL
        )
    )
);

CREATE UNIQUE INDEX idx_claims_voucher_user ON claims (voucher_id, user_id);
CREATE INDEX idx_claims_voucher_status ON claims (voucher_id, status);
CREATE INDEX idx_claims_report ON claims (voucher_id, status) INCLUDE (discount_applied, original_amount);
