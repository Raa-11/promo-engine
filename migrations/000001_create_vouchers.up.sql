CREATE TABLE vouchers (
    id                     BIGSERIAL       PRIMARY KEY,
    code                   VARCHAR(50)     NOT NULL,
    discount_type          VARCHAR(20)     NOT NULL,
    discount_value         NUMERIC(15,4)   NOT NULL,
    max_uses               INT             NOT NULL,
    claim_count            INT             NOT NULL DEFAULT 0,
    expires_at             TIMESTAMPTZ     NOT NULL,
    min_transaction_amount NUMERIC(15,4)   NOT NULL DEFAULT 0,
    created_at             TIMESTAMPTZ     NOT NULL DEFAULT NOW(),

    CONSTRAINT vouchers_code_unique
        UNIQUE (code),
    CONSTRAINT check_discount_type
        CHECK (discount_type IN ('flat', 'percent')),
    CONSTRAINT vouchers_discount_value_positive
        CHECK (discount_value > 0),
    CONSTRAINT vouchers_discount_percent_range
        CHECK (discount_type != 'percent' OR (discount_value > 0 AND discount_value <= 100)),
    CONSTRAINT vouchers_max_uses_positive
        CHECK (max_uses > 0),
    CONSTRAINT vouchers_claim_count_non_negative
        CHECK (claim_count >= 0),
    CONSTRAINT vouchers_claim_count_within_max
        CHECK (claim_count <= max_uses),
    CONSTRAINT vouchers_min_transaction_non_negative
        CHECK (min_transaction_amount >= 0)
);

CREATE UNIQUE INDEX idx_vouchers_code ON vouchers (code);
CREATE INDEX idx_vouchers_active ON vouchers (code) WHERE claim_count < max_uses;
