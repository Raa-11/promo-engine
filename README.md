# Promo Engine

A voucher management service built in Go. Supports creating, claiming, and redeeming discount vouchers with flat and percentage discount types.

## Requirements

- Go 1.25.6+
- PostgreSQL 17
- Docker & Docker Compose (for containerised setup)

## Quick Start

### Option A — Docker Compose (recommended)

```bash
docker compose up --build
```

The application starts on port `8080`. Migrations run automatically on startup.

### Option B — Local

1. Copy the example config and fill in your database credentials:
   ```bash
   cp config.example.yml config.yml
   ```

2. Edit `config.yml`:
   ```yaml
   app:
     mode: development
     docs_user: admin
     docs_password: admin

   db:
     host: localhost
     port: 5432
     username: postgres
     password: yourpassword
     db_name: promo_engine
     migrate_path: ./migrations
     migrate_mode: up
   ```

3. Run:
   ```bash
   go run .
   ```

## Configuration

All settings can be provided via environment variables (they take precedence over `config.yml`).

### Application

| Variable | Default | Description |
|---|---|---|
| `APP_NAME` | `promo-engine` | Service name, included in every log line |
| `APP_MODE` | `production` | `development` (text logs) or `production` (JSON logs) |
| `APP_PORT` | `8080` | HTTP listen port |
| `LOG_DIR` | `data/logs/` | Directory for log files; logs also always go to stdout |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |
| `DOCS_USER` | `admin` | Username for Swagger UI basic auth |
| `DOCS_PASSWORD` | `admin` | Password for Swagger UI basic auth |

### Database

| Variable | Default | Description |
|---|---|---|
| `POSTGRES_HOST` | `localhost` | Database host |
| `POSTGRES_PORT` | `5432` | Database port |
| `POSTGRES_USER` | — | Database user |
| `POSTGRES_PASSWORD` | — | Database password |
| `POSTGRES_DBNAME` | — | Database name |
| `POSTGRES_SSL_MODE` | `disable` | `disable`, `require`, `verify-full`, etc. |
| `POSTGRES_CONN_MIN` | `0` | Min pool connections |
| `POSTGRES_CONN_MAX` | `0` | Max pool connections |
| `POSTGRES_CONN_LIFETIME` | `0` | Max connection lifetime in seconds (`0` = unlimited) |
| `POSTGRES_MIGRATE_PATH` | — | Path to migration files (e.g. `./migrations`) |
| `POSTGRES_MIGRATE_MODE` | `up` | `up` or `down` |
| `POSTGRES_MIGRATE_VERSION` | `0` | Target migration version (`0` = migrate all) |

## API Documentation

Interactive Swagger UI is available at:

```
http://localhost:8080/docs/
```

Access requires **HTTP Basic Auth**. Default credentials are `admin` / `admin` and can be changed via `DOCS_USER` and `DOCS_PASSWORD`.

The raw OpenAPI 3.0 spec is served at `/docs/openapi.yaml`. The spec file is embedded into the binary at build time — no extra files needed at runtime.

## Health Check

```
GET /ping
```

Returns `200 OK` with body `pong`. Used by Docker `HEALTHCHECK` and load balancers to verify the service is alive.

## Running Tests

Tests require Docker (used by testcontainers-go to spin up a real PostgreSQL instance):

```bash
# All tests
go test ./...

# With race detector
go test -race ./...

# Single package
go test -v ./business/voucher_service/...

# Coverage report
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

## API Reference

Base path: `/api/v1`

All responses share a common envelope:

```json
{
  "code": 200,
  "message": "success",
  "data": { ... }
}
```

Error responses follow the same shape with a descriptive `message` and no `data` field:

```json
{
  "code": 422,
  "message": "voucher expired"
}
```

---

### POST /api/v1/vouchers — Create Voucher

**Request**

```json
{
  "code": "SUMMER10",
  "discount_type": "percent",
  "discount_value": 10,
  "max_uses": 100,
  "expires_at": "2026-12-31T23:59:59Z",
  "min_transaction_amount": 50000
}
```

| Field | Type | Description |
|---|---|---|
| `code` | string | Unique voucher code |
| `discount_type` | `flat` \| `percent` | `flat` deducts a fixed amount; `percent` deducts a percentage (0–100) |
| `discount_value` | number | Amount (flat) or percentage (percent) |
| `max_uses` | integer | Maximum number of claims |
| `expires_at` | ISO 8601 | Expiry timestamp (must be in the future) |
| `min_transaction_amount` | number | Minimum transaction amount required to redeem (`0` = no minimum) |

**Response — `201 Created`**

```json
{
  "code": 201,
  "message": "success",
  "data": {
    "code": "SUMMER10",
    "discount_type": "percent",
    "discount_value": 10,
    "max_uses": 100,
    "expires_at": "2026-12-31T23:59:59Z",
    "min_transaction_amount": 50000
  }
}
```

**Error codes**

| Status | Reason |
|---|---|
| `400` | Malformed JSON |
| `409` | `code` already exists |
| `422` | Validation failure (invalid discount type, value out of range, `expires_at` in the past, etc.) |

---

### GET /api/v1/vouchers/{code} — Get Voucher

**Response — `200 OK`**

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "code": "SUMMER10",
    "discount_type": "percent",
    "discount_value": 10,
    "max_uses": 100,
    "claim_count": 42,
    "remaining": 58,
    "expires_at": "2026-12-31T23:59:59Z",
    "min_transaction_amount": 50000,
    "created_at": "2026-04-26T10:00:00Z"
  }
}
```

`remaining` is `max_uses - claim_count`.

**Error codes**

| Status | Reason |
|---|---|
| `404` | Voucher code not found |

---

### POST /api/v1/vouchers/{code}/claim — Claim Voucher

Rate-limited to **5 requests per user per minute** per voucher. Exceeding the limit returns `429`.

**Request**

```json
{ "user_id": "user-123" }
```

**Response — `201 Created`**

```json
{
  "code": 201,
  "message": "success",
  "data": {
    "user_id": "user-123",
    "code": "SUMMER10",
    "status": "CLAIMED"
  }
}
```

**Error codes**

| Status | Reason |
|---|---|
| `400` | Malformed JSON or missing `user_id` |
| `404` | Voucher code not found |
| `409` | User has already claimed this voucher |
| `422` | Voucher is expired or max uses has been reached |
| `429` | Rate limit exceeded (5 req/user/min per voucher) |

---

### POST /api/v1/vouchers/{code}/redeem — Redeem Voucher

**Request**

```json
{
  "user_id": "user-123",
  "transaction_amount": 150000
}
```

**Response — `200 OK`**

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "original_amount": 150000,
    "discount_applied": 15000,
    "final_amount": 135000
  }
}
```

A claim can only be redeemed **once**. Any subsequent redeem attempt returns `409 Conflict` regardless of the amount.

Discount calculation:
- `percent` — `discount_applied = transaction_amount × discount_value / 100`
- `flat` — `discount_applied = min(discount_value, transaction_amount)` (capped so `final_amount` never goes below zero)

**Error codes**

| Status | Reason |
|---|---|
| `400` | Malformed JSON or missing/invalid fields |
| `404` | No claim found for this user and voucher |
| `409` | Voucher already redeemed |
| `422` | `transaction_amount` is below `min_transaction_amount` |

---

### GET /api/v1/vouchers/{code}/claims — List Claims

**Query parameters**

| Parameter | Default | Description |
|---|---|---|
| `page` | `1` | Page number (1-based) |
| `limit` | `20` | Page size (max 100) |
| `status` | — | Filter by status: `claimed` or `redeemed` (case-insensitive) |

**Response — `200 OK`**

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "data": [
      {
        "id": 7,
        "voucher_id": 1,
        "user_id": "user-123",
        "status": "REDEEMED",
        "original_amount": 150000,
        "discount_applied": 15000,
        "final_amount": 135000,
        "claimed_at": "2026-04-26T10:05:00Z",
        "redeemed_at": "2026-04-26T10:10:00Z"
      }
    ],
    "page": 1,
    "limit": 20,
    "total": 1
  }
}
```

`original_amount`, `discount_applied`, `final_amount`, and `redeemed_at` are `null` for claims that have not been redeemed yet.

**Error codes**

| Status | Reason |
|---|---|
| `404` | Voucher code not found |

---

### GET /api/v1/vouchers/report/summary — Summary Report

**Response — `200 OK`**

```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "code": "SUMMER10",
      "total_claims": 150,
      "total_redemptions": 98,
      "total_discount_granted": 980000,
      "avg_transaction_amount": 500000
    },
    {
      "code": "FLAT5K",
      "total_claims": 10,
      "total_redemptions": 0,
      "total_discount_granted": 0,
      "avg_transaction_amount": 0
    }
  ]
}
```

Returns one entry per voucher. Vouchers with no claims return zeros. Backed by a single SQL aggregation query — see [QUERIES.md](QUERIES.md) for the query and index justification.

---

## Design Decisions

### Pragmatic Layered Architecture

The codebase follows a strict layered architecture: `primitive → repository → business → presentation`. Each layer depends only on the layer below it, and outer layers communicate with inner layers through interfaces. This makes the business logic independently testable without HTTP or database infrastructure. By returning repository models directly (rather than mapping to strict domain entities), we avoid redundant memory allocations and boilerplate loops, favoring Go's idiom of simplicity over dogmatic Clean Architecture.

---

### Per-API Design Rationale

#### 1. POST /vouchers — Create Voucher

**Logic flow:**

1. Validate all fields in-memory first (code not empty, discount_type valid, discount_value > 0, percent ≤ 100, max_uses > 0, expires_at in the future, min_transaction_amount ≥ 0).
2. All validation issues are collected before returning — the caller sees every invalid field at once, not one at a time.
3. Insert into database. If the `UNIQUE (code)` constraint fires, return `409 Conflict`.

**Why validate in-memory first?** Hitting the database for an obviously invalid request (e.g. empty code) wastes a connection from the pool. Cheap checks run first; expensive I/O runs only after all preconditions pass.

**Why collect all issues?** Returning one error at a time forces the client to play whack-a-mole. Collecting all issues in a single `422` response is a better API design because frontend forms can highlight every invalid field simultaneously.

**Why rely on the DB constraint for duplicate codes?** A `SELECT` → `INSERT` pattern has a time-of-check-to-time-of-use (TOCTOU) race. Two concurrent requests with the same code could both see "code not found" and both try to insert. The unique constraint at the database level eliminates this race entirely — only one insert succeeds, the other gets a constraint violation that the repository layer translates to `409`.

**Trade-off:** Validation errors use a structured format (`RequestValidationError` with field-level issues) instead of a simple string. This adds code complexity but produces much better API responses for frontend consumers.

---

#### 2. POST /vouchers/:code/claim — Claim Voucher

**Logic flow:**

1. Validate inputs (code and user_id not empty).
2. Rate limiter check — 5 requests per user per voucher per minute.
3. Inside a `READ COMMITTED` transaction:
   - **Step A**: `AtomicIncrementClaim` — a conditional `UPDATE` that increments `claim_count` only if the voucher exists, is not expired, and has remaining capacity.
   - **Step B** (only on failure): A follow-up `SELECT` determines the exact failure reason.
   - **Step C** (only on success): `INSERT` into claims with `ON CONFLICT DO NOTHING`.

**Why UPDATE first instead of SELECT → check → UPDATE?**

This is the most critical design decision in the service. The alternative (check-then-act) would be:

```
1. SELECT voucher WHERE code = 'X'          → found, not expired, has capacity ✅
2. ... time passes, other goroutines run ...
3. UPDATE vouchers SET claim_count + 1      → but another goroutine already filled it!
```

The check-then-act approach has a race condition between step 1 and step 3. Twenty goroutines could all pass the SELECT check simultaneously, then all try to UPDATE — violating the `max_uses` invariant.

The UPDATE-first approach combines the check and the mutation into a single atomic SQL statement:

```sql
UPDATE vouchers
SET    claim_count = claim_count + 1
WHERE  code        = $1
  AND  claim_count < max_uses
  AND  expires_at  > NOW()
RETURNING id
```

PostgreSQL acquires a row-level lock during the UPDATE. Twenty concurrent requests hitting this statement will serialize at the row level — exactly one sees `claim_count < max_uses` as true, the remaining 19 see the already-incremented value and match zero rows. No application-level mutex or `SELECT FOR UPDATE` is needed.

**Why is the failure-diagnosis SELECT acceptable?** It only runs on the error path (voucher not found, expired, or full). The happy path — a successful claim — executes just the one UPDATE + one INSERT. Optimizing for the common case keeps latency low for real users.

**Why `ON CONFLICT DO NOTHING` for the claim insert?** This is a second layer of protection against duplicate claims. If two requests for the same `(voucher_id, user_id)` somehow both pass the atomic increment (shouldn't happen, but defense-in-depth), the unique constraint `claims_voucher_user_unique` prevents a duplicate claim row. The `DO NOTHING` approach avoids raising a hard error — the repository detects the missing `RETURNING` row and translates it to `409 Already Claimed`.

**Why wrap in a transaction?** The atomic increment and the claim insert must be all-or-nothing. If the claim insert fails (e.g., duplicate user), the transaction rolls back, undoing the `claim_count` increment. Without the transaction, the voucher would lose a use slot with no corresponding claim record.

**Trade-off:** The UPDATE-first approach means we cannot distinguish between "voucher not found" and "voucher found but conditions not met" in a single query. The extra SELECT on the failure path adds one round-trip — but only on failures, which are the minority of requests. We chose correctness over saving one query on an error path.

---

#### 3. POST /vouchers/:code/redeem — Redeem Voucher

**Logic flow:**

1. Validate inputs (code, user_id not empty, transaction_amount > 0).
2. Inside a `READ COMMITTED` transaction:
   - **Step A**: `FindByVoucherAndUser` — fetches the claim row with `FOR UPDATE`, joining the voucher table for discount config.
   - **Step B**: Check `status == REDEEMED` → return `409 Already Redeemed`.
   - **Step C**: Check `transaction_amount < min_transaction_amount` → return `422`.
   - **Step D**: Calculate discount using `shopspring/decimal`.
   - **Step E**: `UpdateRedeemed` — set status to `REDEEMED`, write amounts, set `redeemed_at = NOW()`.

**Why `FOR UPDATE` on the claim row?**

Without `FOR UPDATE`, two concurrent redeem requests could both read `status = 'CLAIMED'` simultaneously, both calculate the discount, and both write `status = 'REDEEMED'` — creating a double-redeem. `FOR UPDATE` forces the second request to wait until the first commits. After the first commits with `status = 'REDEEMED'`, the second re-reads the updated row, sees `REDEEMED`, and returns `409`.

**Why check status in application code instead of a `WHERE status = 'CLAIMED'` in the UPDATE?**

We could write `UPDATE claims SET status = 'REDEEMED' WHERE id = $1 AND status = 'CLAIMED'`. If zero rows are affected, we know it was already redeemed. But this approach cannot distinguish between "claim not found" and "claim already redeemed" — both return zero affected rows. By fetching the row first, we can return the precise error: `404 Claim Not Found` vs `409 Already Redeemed`.

**Why `shopspring/decimal` for discount calculation?**

Floating-point arithmetic (`float64`) is not exact. For example, `0.1 + 0.2 ≠ 0.3` in IEEE 754. For monetary calculations — especially when dealing with percentages of transaction amounts — this can result in off-by-one-cent errors. `shopspring/decimal` performs base-10 arithmetic that matches how humans think about money. The conversion back to `float64` happens only at the boundary (when building the API response).

**Why is the logic order validate → fetch claim → check status → check min amount → calculate → update?**

Each step short-circuits on failure, avoiding unnecessary work:
- Validation catches garbage input before touching the database.
- Fetching the claim with `FOR UPDATE` establishes the lock early.
- Checking status before min_amount avoids confusing error messages (if a redeemed voucher also happens to be below min amount, "already redeemed" is the more useful error).
- Calculation and update only happen when all preconditions pass.

**Trade-off:** `shopspring/decimal` is slower than native `float64` (benchmarks show ~10x slower for arithmetic ops). For a voucher service handling hundreds of redeems per second, this is negligible. For a high-frequency trading system, it would matter. We chose correctness over raw speed.

---

#### 4. GET /vouchers/:code — Voucher Detail

**Logic flow:**

1. Validate code is not empty.
2. Query voucher by code, computing `remaining = max_uses - claim_count` inline.

**Why compute `remaining` in SQL?** It avoids the application layer needing to know the formula, and ensures the value is always consistent with the current `claim_count` at query time. No separate field, no stale cache — just a computed expression.

**Trade-off:** Straightforward single-query endpoint. No significant trade-offs here.

---

#### 5. GET /vouchers/:code/claims — Paginated Claim List

**Logic flow:**

1. Pass-through from the service to the repository. No business logic — this is a pure read.
2. Two queries: one for paginated data (`LIMIT/OFFSET`), one for total count.
3. Status filter uses a nullable parameter: `($2::text IS NULL OR c.status = $2::varchar)`.

**Why two queries instead of `COUNT(*) OVER()`?**

PostgreSQL's `COUNT(*) OVER()` window function adds per-row overhead because the planner must compute the total count for every returned row. For typical page sizes (20–100 rows), a separate `COUNT(*)` query is measurably faster. Both queries share identical `WHERE` clauses to keep the count consistent with the returned data.

**Why nullable parameter instead of dynamic SQL?**

Building SQL strings dynamically (e.g. `if status != "" { sql += " AND status = $2" }`) risks SQL injection if not handled carefully and makes the query harder to reason about. The `($2::text IS NULL OR c.status = $2::varchar)` pattern is a single, static, parameterized query that handles both "no filter" and "with filter" cases safely.

**Trade-off:** `LIMIT/OFFSET` pagination becomes slower for large offsets (e.g. page 10,000). Keyset pagination would scale better, but `LIMIT/OFFSET` is simpler to implement and sufficient for a voucher service where claim lists per voucher are unlikely to exceed thousands of rows.

---

#### 6. GET /vouchers/report/summary — Summary Report

**Logic flow:**

1. Run inside a `REPEATABLE READ` transaction to get a consistent snapshot.
2. Single aggregation query joining vouchers with claims, using `LEFT JOIN` so vouchers with zero claims still appear.

**Why `REPEATABLE READ` isolation?**

The summary query reads from both `vouchers` and `claims`. Under `READ COMMITTED`, a concurrent claim/redeem could commit between the planner reading `vouchers` and reading `claims`, leading to slightly inconsistent counts. `REPEATABLE READ` ensures the entire query sees a consistent snapshot as of the transaction start. For a report endpoint, consistency matters more than seeing the absolute latest data.

**Why a single query with `LEFT JOIN` + `GROUP BY`?**

The alternative — fetch all vouchers, then loop and count claims per voucher — produces N+1 queries. For 100 vouchers, that is 101 round-trips. The single aggregation query does the same work in one pass, regardless of the number of vouchers. This is an explicit requirement from the spec ("single SQL query using aggregation").

**Why `FILTER (WHERE ...)` instead of `CASE WHEN`?**

`COUNT(c.id) FILTER (WHERE c.status = 'REDEEMED')` is standard SQL (supported since PostgreSQL 9.4) and is semantically clearer than `SUM(CASE WHEN c.status = 'REDEEMED' THEN 1 ELSE 0 END)`. Both compile to the same execution plan.

**Trade-off:** The query does a full scan of the `vouchers` table joined with `claims`. For millions of vouchers, this would be slow. A materialized view or a background aggregation job would scale better, but adds significant infrastructure complexity. For the expected scale of a voucher service (hundreds to thousands of vouchers), the direct query with proper indexes is sufficient.

---

### Rate Limiter — Sliding Window Log

**Why Sliding Window Log?**
The spec requires a strict "5 requests per user per minute". Token bucket allows initial bursts, while a sliding window log enforces the exact hard limit at any given 60-second window by checking exact timestamps.

**Why In-Memory?**
I implemented this in-process using `sync.Mutex` for simplicity and zero external dependencies (no network latency). 

**Trade-offs:** 
- **Algorithmic:** Sliding window log consumes `O(N)` memory per user (to store `N` timestamps) and `O(N)` time per request to evict old ones, whereas a Token Bucket is `O(1)` for both. However, since our limit `N` is very small (5 requests), this overhead is negligible, making it worth the strict accuracy.
- **In-Memory Storage:** The approach only works for a single-instance deployment and state is lost on restart. If the service needs to scale horizontally in the future, this should be replaced with a distributed store like Redis.

---

### Integration Tests with testcontainers-go

**Why testcontainers-go?**
Mocks cannot catch SQL syntax errors, database constraints, or transaction locking (`FOR UPDATE`). By spinning up a real PostgreSQL container automatically during `go test`, we guarantee our database logic works exactly as it would in production.

**Trade-offs:**
- **Requires Docker:** Anyone running the tests must have Docker installed.
- **Startup Time:** Starting the container adds ~5s of overhead. To mitigate this, we use a single shared container and `TRUNCATE` tables between tests instead of creating new containers per test.
- **No Parallel Tests:** Because tests share one container and wipe data, they must run serially to avoid race conditions affecting each other's state.


## Project Structure

```
promo-engine/
├── primitive/          # Domain types, enums, constants
├── repository/         # Database interfaces + implementations
│   ├── voucher/        # Voucher repository implementation
│   └── claim/          # Claim repository implementation
├── business/           # Business logic, service interfaces
│   ├── ratelimiter/    # Sliding-window rate limiter
│   └── voucher_service/# Voucher service implementation + tests
├── presentation/       # HTTP handlers (one file per endpoint)
│   ├── middleware/     # Canonical log, rate limit, basic auth middleware
│   ├── docs/           # Swagger UI + OpenAPI spec (embedded into binary)
│   └── schema/         # Request/response DTOs
├── conf/               # Logger and database pool setup
├── migrations/         # SQL migration files
├── vendor/             # Vendored dependencies (offline, reproducible builds)
├── main.go
└── config.go
```
