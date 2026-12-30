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
make setup        # copies .env, runs go mod tidy, starts Postgres and Redis (MinIO: `--profile storage`)
make test         # all tests, including the database-backed ledger tests
make run          # API on http://localhost:8080
curl localhost:8080/readyz
```

`make help` lists every target.

To see one gig go all the way through, with `make run` and `make worker`
running, follow the pilot notes in `.env.example` and run `make pilot`. It
seeds its own brand, publisher and campaign, plays a Video Poll, redeems,
pays the publisher out and checks the books. CI runs it on every pull request.

## Layout

See `ARCHITECTURE.md` for the full layout and `CODEBUILDING.md` for the coding
rules (one type or function per file; `models`, `posting`, `repository`,
`services`, `handlers` layers per module; no hardcoded config).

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
split, _ := posting.SplitEngagement(1000, 400, 5000) // Rs 10: Rs 4 user, Rs 3 publisher, Rs 3 Mobtale
entries, _ := posting.VerifiedEngagement(models.EngagementAccounts{
    CampaignBudget: budgetID, UserCredits: userID,
    PublisherPayable: payableID, MobtaleRevenue: revenueID,
}, split)

result, err := ledger.Post(ctx, models.PostRequest{
    Kind:           "engagement_verified",
    IdempotencyKey: "complete:eng_123",
    Entries:        entries,
})
// errors.Is(err, models.ErrInsufficientFunds) → budget exhausted; nothing written
// result.Replayed                             → posted earlier; nothing moved again
```

What the tests prove (`internal/ledger/services/*_test.go`):

- The full flow from the design doc (fund → verified engagement → redemption) leaves every balance correct.
- 50 concurrent debits against a balance of 100 succeed exactly 10 times and never go below zero.
- 20 concurrent posts with the same key move money exactly once.
- A reused key with different entries is rejected.
- Insufficient funds writes nothing and leaves the key free to retry.
- Updates and deletes on ledger rows are refused by the database.

## Configuration

Everything comes from environment variables with safe defaults; see
`.env.example` for the full list. Only `MOBTALE_DATABASE_URL` is required.
The API and worker also read a `.env` file from the directory they start in
(or the file named by `MOBTALE_ENV_FILE`); real environment variables win over
it. A value that can't be read stops startup with the setting's name. The
local Docker stack takes its passwords and ports from the same `.env`.

## Working on this repo with Claude

`CLAUDE.md` holds the project brief, rules and next steps. Claude Code and other
Claude sessions read it automatically, so work can continue from any device.

## Hosted sandbox

`deploy/sandbox` runs the API, worker, dashboard, Gig UI and a demo partner
page on one machine behind Caddy with https. See `deploy/sandbox/README.md`.

## Licence

MIT. See [LICENSE](LICENSE).
