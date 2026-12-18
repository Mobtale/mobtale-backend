# Mobtale backend

Brands fund short sponsored tasks (Micro-Gigs) inside other companies' apps.
Users earn credits they spend in the same app. Mobtale picks the gig, verifies
completion, issues credits once and settles money. Owner: Ayush Shaw.

Read before working:
- `CODEBUILDING.md`: how code is written here (one type or function per file,
  layers, naming over comments, no hardcoded config). Follow it exactly.
- `ARCHITECTURE.md`: system, modules, lifecycle, money model.
- Design doc: https://claude.ai/artifact/V8mwXcdnhiKZwiTE4NS5xS

## Non-negotiables

1. Money is `int64` paise. Only `internal/ledger` writes ledger tables.
2. Every money operation has an idempotency key and balances to zero.
3. The server decides; never trust the SDK for credits or billable events.
4. Credits are scoped to one publisher. No personal data in logs.
5. Never commit to `main` or merge. Branch, test, open a pull request.

## Commands

```bash
make setup   # first time
make lint    # vet + gofmt
make test    # needs MOBTALE_TEST_DATABASE_URL for database tests
make run     # API on :8080
```

## Pilot scope

One advertiser, one publisher, one placement, Video Poll, one partner-scoped
credit type, one redemption path.

## Next, in order

1. Done: `api/openapi.yaml` for the pilot endpoints (validated by `api/openapi_spec_test.go`; change the spec before the handler): `POST /v1/sdk/sessions`,
   `GET /v1/partner/config`, `POST /v1/ad-requests`,
   `POST /v1/engagement-sessions`, `POST /v1/engagements/{id}/complete`,
   `GET /v1/credits/balance`, `GET /v1/credits/transactions`,
   `POST /v1/redemptions`, `POST /v1/redemptions/{id}/confirm|cancel`,
   `POST /v1/events:batch`
2. Done: `tenancy` (brands, publishers, apps, placements, hashed API secrets,
   `/v1/admin` setup routes behind `MOBTALE_ADMIN_TOKEN`, and GET lists of each
   for the dashboard; credential lists never show secrets). Dashboard users and
   roles come with `admin`.
3. Done: `session` (`POST /v1/sdk/sessions`, partner users per publisher and
   environment, hashed tokens, per-app and per-user rate limits, worker
   cleanup of expired sessions, SDK header and minimum-version check. New SDK
   routes register through `sdkOnly` in `internal/routes`)
4. Done: `campaigns` (admin routes to create, view, fund through the ledger,
   approve, pause, resume and end; approve and resume need budget for one
   engagement; reward must be worth less than the price,
   `MOBTALE_CREDIT_VALUE_PAISE`)
5. `decisioning` V0
6. `events`
7. `verification` + `credits`
8. `redemption`
9. Worker: webhooks outbox, rollups, reconciliation

## Open questions (make these config, do not hardcode)

- Value of one credit (assume 1 credit = Rs 1)
- Publisher revenue share (assume 50% of price minus user reward)
- Credit expiry period (expired value goes to Mobtale)
- First publisher and its app platform
