# Queries

This document explains the database schema, indexes, and every SQL query used in the service.

---

## Schema

### Table: `vouchers`

```sql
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
```

**Column explanation:**

| Column | Type | Description |
|---|---|---|
| `id` | `BIGSERIAL` | Auto-incrementing primary key. `BIGSERIAL` (64-bit) avoids overflow on high-volume systems |
| `code` | `VARCHAR(50)` | Human-readable voucher code e.g. `SUMMER10`. Length capped at 50 to keep indexes small |
| `discount_type` | `VARCHAR(20)` | Either `flat` (fixed amount) or `percent` (percentage). Enforced by `check_discount_type` |
| `discount_value` | `NUMERIC(15,4)` | The discount amount or percentage. `NUMERIC` avoids floating-point rounding errors for monetary values |
| `max_uses` | `INT` | Maximum number of times this voucher can be claimed |
| `claim_count` | `INT` | Current number of successful claims. Starts at `0`, incremented atomically by the claim query |
| `expires_at` | `TIMESTAMPTZ` | Expiry timestamp stored in UTC. `TIMESTAMPTZ` converts and stores all values as UTC regardless of client timezone |
| `min_transaction_amount` | `NUMERIC(15,4)` | Minimum purchase amount required to redeem. `0` means no minimum |
| `created_at` | `TIMESTAMPTZ` | Server-generated creation timestamp, defaults to `NOW()` |

**Constraint explanation:**

| Constraint | Purpose |
|---|---|
| `vouchers_code_unique` | Prevents duplicate voucher codes at the database level — the last line of defense if the application layer is bypassed |
| `check_discount_type` | Enforces the enum at the DB level, not just in application code |
| `vouchers_discount_value_positive` | Discount value must be greater than 0 |
| `vouchers_discount_percent_range` | For `percent` type, value must be between 0–100; does not apply to `flat` |
| `vouchers_max_uses_positive` | A voucher with 0 max uses is meaningless |
| `vouchers_claim_count_non_negative` | Guards against bugs that would decrement `claim_count` below zero |
| `vouchers_claim_count_within_max` | Guards against `claim_count` exceeding `max_uses` — this protects the business invariant at the storage level |
| `vouchers_min_transaction_non_negative` | Minimum amount cannot be negative |

---

### Table: `claims`

```sql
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
```

**Column explanation:**

| Column | Type | Description |
|---|---|---|
| `id` | `BIGSERIAL` | Auto-incrementing primary key |
| `voucher_id` | `BIGINT` | Foreign key to `vouchers.id` |
| `user_id` | `VARCHAR(255)` | Identifier of the user who claimed the voucher. Wide enough to accommodate UUIDs, emails, or arbitrary user ID formats |
| `status` | `VARCHAR(20)` | Lifecycle state: `CLAIMED` (claimed but not yet redeemed) or `REDEEMED`. Defaults to `CLAIMED` on insert |
| `original_amount` | `NUMERIC(15,4)` | The transaction amount at redeem time. `NULL` until redeemed |
| `discount_applied` | `NUMERIC(15,4)` | Computed discount amount. `NULL` until redeemed |
| `final_amount` | `NUMERIC(15,4)` | `original_amount - discount_applied`. `NULL` until redeemed |
| `claimed_at` | `TIMESTAMPTZ` | When the claim was created, set by `NOW()` at insert |
| `redeemed_at` | `TIMESTAMPTZ` | When the claim was redeemed, set by `NOW()` at update. `NULL` until redeemed |

**Constraint explanation:**

| Constraint | Purpose |
|---|---|
| `claims_voucher_fk` | Referential integrity — a claim cannot exist for a voucher that does not exist. `ON DELETE RESTRICT` prevents accidentally orphaning claims by deleting a voucher |
| `claims_voucher_user_unique` | One claim per user per voucher. Enforced at DB level; the application's `ON CONFLICT DO NOTHING` relies on this constraint |
| `check_claim_status` | Status must be one of the two known values — prevents invalid states from being written |
| `claims_redeem_fields_consistent` | An all-or-nothing consistency rule: if `status = 'REDEEMED'` then all four redeem fields (`original_amount`, `discount_applied`, `final_amount`, `redeemed_at`) must be present; if `status = 'CLAIMED'` they must all be `NULL`. This makes partial/corrupt redeem states impossible at the storage level |

---

## Indexes

### `idx_vouchers_code` — unique index on `vouchers (code)`

```sql
CREATE UNIQUE INDEX idx_vouchers_code ON vouchers (code);
```

Every claim and redeem request arrives with a voucher `code` string. Without this index, every such lookup is a full table scan. The `UNIQUE` property also duplicates the `vouchers_code_unique` constraint enforcement at the index level, making duplicate-code checks a constant-time operation.

---

### `idx_vouchers_active` — partial index on `vouchers (code)` where `claim_count < max_uses`

```sql
CREATE INDEX idx_vouchers_active ON vouchers (code) WHERE claim_count < max_uses;
```

The atomic claim `UPDATE` filters on `claim_count < max_uses`. A partial index covers only rows that still have remaining capacity — fully-claimed vouchers are excluded entirely. As most vouchers exhaust their quota over time, this index stays small and fast regardless of total voucher count.

---

### `idx_claims_voucher_user` — unique index on `claims (voucher_id, user_id)`

```sql
CREATE UNIQUE INDEX idx_claims_voucher_user ON claims (voucher_id, user_id);
```

Serves two purposes: (1) enforces one-claim-per-user-per-voucher as the last line of defense for concurrent requests that race past the application layer; (2) used by the redeem lookup (`FindByVoucherAndUser`) as an O(log n) point query by `(voucher_id, user_id)`.

---

### `idx_claims_voucher_status` — index on `claims (voucher_id, status)`

```sql
CREATE INDEX idx_claims_voucher_status ON claims (voucher_id, status);
```

Supports `ListByVoucher` with an optional status filter. Without this index, filtering claims by voucher + status requires scanning every claim row for that voucher. The compound key `(voucher_id, status)` lets PostgreSQL jump directly to the matching rows.

---

### `idx_claims_report` — covering index on `claims (voucher_id, status)` including `discount_applied, original_amount`

```sql
CREATE INDEX idx_claims_report ON claims (voucher_id, status) INCLUDE (discount_applied, original_amount);
```

The summary aggregation groups by `voucher_id`, filters by `status`, and reads `discount_applied` and `original_amount`. The `INCLUDE` clause stores those two columns in the index leaf pages. PostgreSQL can then satisfy the entire aggregation without touching the heap (index-only scan) — the highest-impact index for the report endpoint under load.

---

## Queries

### Create Voucher

```sql
INSERT INTO vouchers (code, discount_type, discount_value, max_uses, expires_at, min_transaction_amount)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, code, discount_type, discount_value, max_uses, claim_count,
          expires_at, min_transaction_amount, created_at,
          (max_uses - claim_count) AS remaining
```

`RETURNING` fetches the full row including server-generated `id`, `created_at`, and the computed `remaining` in the same round-trip as the insert — no second `SELECT` needed.

The unique constraint on `code` prevents duplicates at the database level. If a duplicate is inserted, PostgreSQL returns error code `23505`, which the repository layer translates to `409 Conflict`.

---

### Get Voucher by Code

```sql
SELECT id, code, discount_type, discount_value, max_uses, claim_count,
       expires_at, min_transaction_amount, created_at,
       (max_uses - claim_count) AS remaining
FROM   vouchers
WHERE  code = $1
```

Point query on `code`, served by `idx_vouchers_code`. `remaining` is computed inline as `max_uses - claim_count` so the caller never has to subtract manually.

---

### Atomic Claim Increment

This operation uses two queries. The second only runs when the first fails.

**Step 1 — conditional UPDATE:**

```sql
UPDATE vouchers
SET    claim_count = claim_count + 1
WHERE  code        = $1
  AND  claim_count < max_uses
  AND  expires_at  > NOW()
RETURNING id
```

The core of race-condition safety. PostgreSQL acquires a row-level lock on the matched voucher row for the duration of the statement. Twenty concurrent requests for a voucher with `max_uses: 1` will all hit this statement, but only the first finds `claim_count < max_uses` true — the rest see the already-incremented value and match nothing. No application-level mutex or `SELECT FOR UPDATE` is needed.

If `RETURNING id` yields no row, the voucher either does not exist, is expired, or is fully claimed.

**Step 2 — failure diagnosis SELECT:**

```sql
SELECT claim_count, max_uses, expires_at FROM vouchers WHERE code = $1
```

Run only when Step 1 returns nothing. Reads the current state to distinguish between the three failure reasons (not found, expired, limit reached) so the API can return the correct error code. Plain `SELECT` — no locking needed since we are only classifying a failure that has already occurred.

---

### Create Claim

```sql
INSERT INTO claims (voucher_id, user_id)
VALUES ($1, $2)
ON CONFLICT (voucher_id, user_id) DO NOTHING
RETURNING id, voucher_id, user_id, status,
          original_amount, discount_applied, final_amount,
          claimed_at, redeemed_at
```

`ON CONFLICT DO NOTHING` is a second layer of duplicate-claim protection. If two requests for the same `(voucher_id, user_id)` race past the application layer, only one `INSERT` succeeds; the other silently no-ops. When `DO NOTHING` fires, no row is returned — the repository treats the missing `RETURNING` row as a conflict and returns `409` to the caller.

Default values set by the database: `status = 'CLAIMED'`, `claimed_at = NOW()`. Amount fields start as `NULL`, enforced by the `claims_redeem_fields_consistent` check constraint.

---

### Find Claim for Redeem

```sql
SELECT c.id, c.voucher_id, c.user_id, c.status,
       c.original_amount, c.discount_applied, c.final_amount,
       c.claimed_at, c.redeemed_at,
       v.discount_type, v.discount_value, v.min_transaction_amount
FROM   claims c
JOIN   vouchers v ON c.voucher_id = v.id
WHERE  v.code    = $1
  AND  c.user_id = $2
FOR UPDATE
```

`FOR UPDATE` locks the claim row for the duration of the enclosing transaction. This prevents two concurrent redeem requests for the same claim from both reading `status = 'CLAIMED'` and both writing `status = 'REDEEMED'`. The second request blocks until the first commits, then re-reads the now-`REDEEMED` row and returns `409 Conflict`.

The `JOIN` fetches voucher discount config in the same query so the redeem calculation does not need a separate voucher lookup.

---

### Update Claim to Redeemed

```sql
UPDATE claims
SET    status           = 'REDEEMED',
       original_amount  = $1,
       discount_applied = $2,
       final_amount     = $3,
       redeemed_at      = NOW()
WHERE  id = $4
RETURNING id, voucher_id, user_id, status,
          original_amount, discount_applied, final_amount,
          claimed_at, redeemed_at
```

Updates by primary key `id` — O(log n) lookup on the `BIGSERIAL PRIMARY KEY` index. `RETURNING` confirms the update applied and provides the server-set `redeemed_at` in one round-trip.

---

### List Claims (paginated)

**Data query:**

```sql
SELECT c.id, c.voucher_id, c.user_id, c.status,
       c.original_amount, c.discount_applied, c.final_amount,
       c.claimed_at, c.redeemed_at
FROM   claims c
JOIN   vouchers v ON c.voucher_id = v.id
WHERE  v.code = $1
  AND  ($2::text IS NULL OR c.status = $2::varchar)
ORDER  BY c.claimed_at DESC
LIMIT  $3 OFFSET $4
```

**Count query:**

```sql
SELECT COUNT(*)
FROM   claims c
JOIN   vouchers v ON c.voucher_id = v.id
WHERE  v.code = $1
  AND  ($2::text IS NULL OR c.status = $2::varchar)
```

The `($2::text IS NULL OR c.status = $2::varchar)` pattern passes the status filter as a nullable parameter. When `$2` is `NULL` (no filter), the predicate short-circuits to `TRUE` and all claims are returned. When `$2` is `'CLAIMED'` or `'REDEEMED'`, only matching rows are included. This avoids dynamic SQL string building.

The status value is always uppercased by the presentation layer before being passed in, so `?status=claimed` and `?status=CLAIMED` are treated identically.

Two separate queries (data + count) are used because PostgreSQL window functions like `COUNT(*) OVER()` add per-row overhead that is measurably slower than a separate `COUNT(*)` for typical page sizes. Both queries share identical `WHERE` clauses to keep counts consistent with the returned rows.

---

### Summary Report

```sql
SELECT
    v.code,
    COUNT(c.id)                                                               AS total_claims,
    COUNT(c.id) FILTER (WHERE c.status = 'REDEEMED')                         AS total_redemptions,
    COALESCE(SUM(c.discount_applied), 0)                                      AS total_discount_granted,
    COALESCE(AVG(c.original_amount) FILTER (WHERE c.status = 'REDEEMED'), 0) AS avg_transaction_amount
FROM  vouchers v
LEFT  JOIN claims c ON c.voucher_id = v.id
GROUP BY v.id, v.code
ORDER BY v.code
```

`LEFT JOIN` ensures vouchers with zero claims still appear in the result with all counters at zero via `COALESCE`. Fetching all vouchers first then querying claims per voucher produces N+1 round-trips — this single aggregation query does the same work in one pass.

**Column breakdown:**

| Column | Explanation |
|---|---|
| `total_claims` | All claims for the voucher regardless of status |
| `total_redemptions` | Claims that reached `REDEEMED` status, using `FILTER` to apply the condition inside the aggregate |
| `total_discount_granted` | Sum of `discount_applied` across all redeemed claims; `COALESCE` converts `NULL` (no redeemed claims) to `0` |
| `avg_transaction_amount` | Average `original_amount` for redeemed claims only; `COALESCE` converts `NULL` to `0` when there are no redemptions |

`FILTER (WHERE c.status = 'REDEEMED')` applies a predicate inside the aggregate without a subquery or `CASE` expression — it is standard SQL and compiles to the same plan as `CASE WHEN status = 'REDEEMED' THEN value END` but is easier to read.
