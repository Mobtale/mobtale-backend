# Mobtale backend

Go backend for Mobtale: brands fund sponsored Micro-Gigs, publisher apps show them
through the Mobtale SDK, users earn partner-scoped credits, and Mobtale verifies,
records and settles every movement of money.

One repository, two binaries:

| Binary | What it does |
| --- | --- |
| `cmd/api` | HTTP API for the SDK, partner backends and dashboards |
| `cmd/worker` | Background jobs: ledger integrity now; events, rollups, webhooks, pacing and settlement next |

## Quick start

Needs Go 1.24+ and Docker.

```bash
make setup        # copies .env, runs go mod tidy, starts Postgres/Redis/MinIO
make test         # all tests, including the database-backed ledger tests
make run          # API on http://localhost:8080
curl localhost:8080/readyz
```

`make help` lists every target.

## Layout

```
cmd/
  api/            HTTP server entry point
  worker/         background worker entry point
internal/
  ledger/         double-entry ledger (the ONLY writer of money tables)
    posting/      pure money rules: validation, splits, reversals (no database)
  platform/
    config/       environment-based configuration
    db/           Postgres pool + embedded SQL migrations
    httpx/        JSON responses, error shape, request IDs, access logs
scripts/          local database set-up
```

Planned modules, one folder each under `internal/`: `tenancy`, `session`,
`campaigns`, `decisioning`, `events`, `verification`, `credits`, `redemption`,
`webhooks`, `reporting`, `admin`.

## Ground rules

1. **Money is integer paise.** Never floats.
2. **Only `internal/ledger` writes ledger tables.** Other modules call `ledger.Post`.
3. **Every money operation has an idempotency key**, e.g. `complete:<engagement_id>`
   or `redeem:<publisher>:<order>`. A retry with the same key never moves money twice.
4. **Every transaction balances.** Entries sum to zero, or the post is rejected.
5. **The ledger is append-only.** Corrections are reversal transactions;
   the database blocks updates and deletes.
6. **The client reports, the server decides.** Nothing billable is trusted from the SDK.

## The ledger in one example

```go
split, _ := posting.SplitEngagement(1000, 400, 5000) // Rs 10 CPVE: Rs 4 user, Rs 3 publisher, Rs 3 Mobtale
entries, _ := posting.VerifiedEngagement(posting.EngagementAccounts{
    CampaignBudget: budgetID, UserCredits: userID,
    PublisherPayable: payableID, MobtaleRevenue: revenueID,
}, split)

res, err := l.Post(ctx, ledger.PostRequest{
    Kind:           "engagement_verified",
    IdempotencyKey: "complete:eng_123",
    Entries:        entries,
})
// err == ledger.ErrInsufficientFunds → campaign budget is exhausted; nothing written
// res.Replayed == true               → already posted earlier; nothing moved again
```

What the tests prove (`internal/ledger/ledger_test.go`):

- The full flow from the design doc (fund → verified engagement → redemption) leaves every balance correct.
- 50 concurrent debits against a balance of 100 succeed exactly 10 times and never go below zero.
- 20 concurrent posts with the same key move money exactly once.
- A reused key with different entries is rejected.
- Insufficient funds writes nothing and leaves the key free to retry.
- Updates and deletes on ledger rows are refused by the database.

## Configuration

All settings come from environment variables; see `.env.example`.

| Variable | Default | Notes |
| --- | --- | --- |
| `MOBTALE_DATABASE_URL` | (required) | Postgres connection string |
| `MOBTALE_HTTP_ADDR` | `:8080` | API listen address |
| `MOBTALE_REDIS_URL` | `redis://localhost:6379/0` | Not used yet |
| `MOBTALE_AUTO_MIGRATE` | `true` | Apply migrations on start-up |
| `MOBTALE_ENV` | `dev` | `dev`, `staging`, `production` |
| `MOBTALE_TEST_DATABASE_URL` | (unset) | Enables database tests; this database is wiped |

## Note on go.sum

This first version was written without network access to the Go module proxy,
so `go.sum` is not committed yet. On your machine, run `go mod tidy` (done by
`make setup`) and commit the `go.sum` it creates. CI runs `go mod tidy` before
building, so it passes either way.
# mobtale-backend
