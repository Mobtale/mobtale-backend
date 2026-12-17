# Mobtale backend: project brief for Claude

Read this before working in this repo. It is the shared context for every
Claude session (chat, Claude Code, Duet), on any device.

## What Mobtale is

Mobtale lets brands run short sponsored tasks (Micro-Gigs) inside other
companies' apps. Users of those apps earn credits they spend in the same app.
Mobtale decides which gig to show, verifies it was really completed, issues
credits exactly once, and settles money between the brand, the app and itself.

Example: Nykaa (brand) funds a campaign. A coffee app (publisher) embeds the
Mobtale SDK. A user watches Nykaa's video and answers one question (Video Poll),
earns credits, and spends them on a coffee in that app.

- Design doc: https://claude.ai/artifact/V8mwXcdnhiKZwiTE4NS5xS
- Owner: Ayush Shaw

## Pilot scope (MVP)

One advertiser, one publisher, one placement, one format (Video Poll), one
partner-scoped credit type, one redemption path. Build the foundation for more;
do not build every SDK or advanced AI in the pilot.

## Architecture

- One Go service (`cmd/api`) and one Go worker (`cmd/worker`), same repo.
- Postgres is the source of truth. Redis for sessions, caps, pacing, cache.
  Object storage + CDN for videos.
- Modules live in `internal/<module>/`, each owning its own tables. Modules call
  each other through Go interfaces, never by reading each other's tables.

Planned modules: `tenancy`, `session`, `campaigns`, `decisioning`, `events`,
`verification`, `ledger` (done), `credits`, `redemption`, `webhooks`,
`reporting`, `admin`.

## Rules that must not be broken

1. Money is integer paise (`int64`). Never floats.
2. Only `internal/ledger` writes ledger tables. Everything else calls `ledger.Post`.
3. Every money operation has an idempotency key, e.g. `complete:<engagement_id>`,
   `redeem:<publisher_id>:<order_id>`. Retries must never move money twice.
4. Every ledger transaction balances (entries sum to zero). The ledger is
   append-only; corrections are reversal transactions.
5. The client reports, the server decides. Never trust credits, balances or
   billable events from the SDK.
6. Credits are scoped to one publisher. Never join users across publishers.
7. No personal data (phone, email, name) in logs.
8. Every new behaviour gets tests. Database tests use `MOBTALE_TEST_DATABASE_URL`.

## How to work in this repo

- Never commit to `main`. Work on a branch, open a pull request, let CI pass.
  Ayush reviews and merges.
- Contract first: change the OpenAPI spec (`api/openapi.yaml`, once it exists)
  before changing handlers.
- Run before pushing: `make lint` and `make test`.
- New SQL goes in a new numbered file in `internal/platform/db/migrations/`.
  Never edit a migration that has been merged.
- Keep pull requests small: one module or one feature each.

## Status

Done:
- Repo skeleton, config, HTTP helpers, migrations, CI
- Ledger: idempotent, balanced, append-only, row-locked; tested against Postgres
- Posting rules: campaign funding, engagement split, redemption, reversal

Next, in order:
1. `api/openapi.yaml` for the pilot endpoints: `POST /v1/sdk/sessions`,
   `GET /v1/partner/config`, `POST /v1/ad-requests`,
   `POST /v1/engagement-sessions`, `POST /v1/engagements/{id}/complete`,
   `GET /v1/credits/balance`, `GET /v1/credits/transactions`,
   `POST /v1/redemptions`, `POST /v1/redemptions/{id}/confirm|cancel`,
   `POST /v1/events:batch`
2. `tenancy`: organisations, publishers, apps, placements, API credentials
3. `session`: partner secret exchanged for a short-lived user session token
4. `campaigns`: create, fund (ledger), approve, pause; budgets and schedules
5. `decisioning` V0: hard filters + priority, signed `delivery_id`, decision log
6. `events`: batch ingest with dedupe on session + sequence number
7. `verification` + `credits`: start token, completion checks, ledger posting
8. `redemption`: reserve, confirm, cancel
9. Worker jobs: webhooks (outbox), rollups, reconciliation

Open questions for the founder (do not guess these in code; make them config):
- Value of one credit (assume 1 credit = Rs 1 for now)
- Publisher revenue share formula (assume 50% of price minus user reward)
- Credit expiry and who keeps expired value
- First publisher and its app platform
