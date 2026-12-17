# Code building standards

How code is written in this repo. Every change follows these rules; reviews
check against them.

## 1. Files and layout

- **One type per file.** The file is named after the type: `post_request.go`
  holds `PostRequest`.
- **One function (or one method) per file**, named after it: `split_engagement.go`
  holds `SplitEngagement`; `post.go` holds `(*Ledger).Post`. Small private
  helpers used only by that function may live in the same file.
- **Tests mirror the file they test:** `split_engagement_test.go`. Shared test
  helpers go in `helpers_test.go` or `setup_test.go`.
- **SQL lives next to the function that runs it**, as a named `const` at the top
  of the file (`const lockAccountsSQL = ...`). No inline SQL strings in calls.
- **Migrations** are new numbered files in `internal/platform/db/migrations/`.
  A merged migration is never edited.

## 2. Module structure

Each business module lives in `internal/<module>/` with the same layers:

| Folder | Holds | May import |
| --- | --- | --- |
| `models/` | Types, constants, sentinel errors. No logic beyond tiny helpers on the type. | stdlib only |
| `posting/` or `rules/` | Pure business rules. No I/O, no database. | `models` |
| `repository/` | One SQL operation per file. Takes a `Querier` or `pgx.Tx`. | `models`, pgx |
| `services/` | Orchestration: transactions, calling rules and repository. | `models`, rules, `repository` |
| `handlers/` | HTTP: decode request, call service, encode response. | `models`, `services`, `httpx` |

Rules:
- Dependencies point one way: `handlers → services → repository / rules → models`.
- A module never imports another module's `repository`. Cross-module calls go
  through the other module's `services`.
- Shared infrastructure lives in `internal/platform/` (config, db, httpx, logging).
- Routes are registered only in `internal/routes/`.
- Process wiring lives in `internal/app/`. `cmd/*/main.go` stays one line.

Import aliases when a layer name clashes: `ledgerservices`, `ledgermodels`,
`campaignservices`.

## 3. Naming over comments

- **Names carry the meaning.** Prefer `checkAccountsCanApply`,
  `ClaimIdempotencyKey`, `SortedAccountIDs` over short names plus a comment.
- **Comments only for the non-obvious "why"**: a locking order, a rounding rule,
  a concurrency guarantee. Never restate what the code says.
- No package-level doc essays. No comment on a type or function whose name
  already explains it.
- Booleans read as questions: `claimed`, `replayed`, `allowNegative`, `AddsUp()`.
- Units in names when not obvious: `pricePaise`, `publisherBasisPoints`,
  `readinessTimeout`.
- Avoid stutter: `services.Ledger`, not `services.LedgerService`.

## 4. Configuration

- **Nothing hardcoded.** Every timeout, limit, interval, address and URL comes
  from `internal/platform/config`, loaded from environment variables with a
  safe default.
- New settings: add a field to the matching struct (`HTTP`, `Database`,
  `Worker`, ...), read it in `load.go`, document it in `.env.example`.
- Business constants that are part of a rule (e.g. `fullShareBasisPoints`)
  are named constants in the file that uses them.
- Values the founder has not decided yet (credit value, revenue share) are
  config, never constants.

## 5. Go practices

- `context.Context` is the first parameter of anything that does I/O.
- Return errors, never panic in library code. Wrap with context:
  `fmt.Errorf("lock accounts: %w", err)`.
- Sentinel errors live in `models/errors.go`; callers check with `errors.Is`.
- Accept interfaces, return concrete types. Define small interfaces where they
  are used (`repository.Querier`).
- Constructors are `NewX(deps) *X`. No package-level mutable state, no `init()`.
- Close what you open: `defer rows.Close()`, `defer tx.Rollback(ctx)`.
- Goroutines always have a way to stop (context or channel).
- `gofmt` and `go vet` clean, always.

## 6. Money and data rules

- Money is `int64` paise. Never `float`.
- Only `internal/ledger` writes ledger tables; others call `ledgerservices.Ledger.Post`.
- Every money operation has an idempotency key: `complete:<engagement_id>`,
  `redeem:<publisher_id>:<order_id>`, `reverse:<original_key>`.
- Ledger transactions balance to zero and are append-only.
- Never trust the client for credits, balances or billable events.
- Users are scoped per publisher. No cross-publisher joins.
- No personal data (phone, email, name) in logs or error messages.

## 7. HTTP

- Errors use `httpx.WriteError` with a stable `code` (`DAILY_CAP_REACHED`),
  a developer `message`, the request ID and `retryable`.
- Handlers stay thin: decode, validate, call one service method, encode.
- Every route is versioned (`/v1/...`) and described in `api/openapi.yaml`
  before it is implemented.

## 8. Tests

- Every new function gets a test in its mirror `_test.go` file.
- Table-driven tests for rules with several cases.
- Pure rules are tested without a database.
- Database behaviour is tested against real Postgres via
  `MOBTALE_TEST_DATABASE_URL`, never mocks.
- Money code must have tests for: balance after the flow, duplicate retries,
  concurrent requests, and failure leaving nothing written.

## 9. Workflow

- Branch from `main`, one module or feature per pull request.
- Run `make lint` and `make test` before pushing; CI must pass.
- Ayush reviews and merges. Claude never merges to `main`.
