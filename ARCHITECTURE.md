# Architecture

Full design doc with diagrams: https://claude.ai/artifact/V8mwXcdnhiKZwiTE4NS5xS

## System

```
Partner app (SDK + hosted Gig UI) ─┐
Partner backend (API secret) ──────┼─► API gateway ─► Go API (cmd/api) ─► Postgres (source of truth)
Dashboards (Next.js) ──────────────┘                                    ├► Redis (sessions, caps, pacing, cache)
                                                                         └► Object storage + CDN (videos)
                                    Go worker (cmd/worker) ─► Postgres / Redis / partner webhooks
```

- **One Go service, one Go worker**, same repo and codebase. Modules call each
  other through Go interfaces in one process: no network hops, no distributed
  transactions.
- **Postgres** holds tenants, campaigns, ledger, credits, events, rollups,
  outbox and audit. Money changes and their webhook outbox rows commit in one
  transaction.
- **Redis** is never the source of truth; everything in it can be rebuilt.

## Repo layout

```
cmd/api/main.go            one line: os.Exit(app.RunAPI())
cmd/worker/main.go         one line: os.Exit(app.RunWorker())
cmd/pilot/main.go          one line: os.Exit(app.RunPilot()); one gig end to end
internal/
  app/                     process wiring: config, db, server, shutdown
  routes/                  every HTTP route registered here
  handlers/                cross-cutting handlers (health)
  jobs/                    worker jobs
  pilot/                   the run-through `make pilot` plays against a live API
  ledger/                  module (see below)
  <module>/                tenancy, session, campaigns, decisioning, events,
                           verification, credits, redemption, webhooks,
                           reporting, admin
  platform/
    config/                env-based config, one struct per area
    db/                    pool, embedded migrations
    httpx/                 JSON, errors, request IDs, access log, recover
    logging/               slog JSON logger
```

Module layout (example: `ledger`):

```
internal/ledger/
  models/        Entry, Account, PostRequest, PostResult, errors ...  (one type per file)
  posting/       Validate, SplitEngagement, VerifiedEngagement ...   (pure rules)
  repository/    UpsertAccount, LockAccounts, WriteEntries ...       (one query per file)
  services/      Ledger.Post, Ledger.EnsureAccount, CheckIntegrity   (orchestration)
```

## Modules

| Module | Responsibility | Status |
| --- | --- | --- |
| `ledger` | Double-entry money: accounts, balanced idempotent transactions, integrity | Done |
| `tenancy` | Brands, publishers, apps, placements, blocked brands, API credentials; admin lists of each (brands and publishers paged by id, credentials without secrets) | Done |
| `session` | Partner secret → short-lived user session token | Done |
| `campaigns` | Lifecycle, budgets (funded and refunded via ledger), daily budgets, schedules, creatives, admin list | Done |
| `decisioning` | Eligibility filters (schedule, budgets, placement, daily pacing, blocked brands, user caps) + ranking, budget held by open deliveries, signed `delivery_id`, decision and delivery log, rate limit | Done (V0) |
| `events` | Batched SDK analytics events, dedupe by session + sequence, linked to signed deliveries, per-session rate limit, retention cleanup, daily summaries rolled up by the worker and served to admins | Done |
| `verification` | Engagement start with a signed start token, completion checks (token, poll answer, minimum watch time, same device, daily caps), one payout per engagement, rejection reasons kept server-side | Done |
| `credits` | Partner-scoped balances and history (session or partner secret), pays verified engagements through the ledger; sandbox paid from a sandbox account; the worker expires old credits oldest first when MOBTALE_CREDIT_EXPIRE_AFTER_DAYS is set, and their value goes to Mobtale's revenue; an admin can reverse a verified engagement's payment (fraud, brand refund, mistake) unless the user already spent the credits or the publisher was paid out | Done (balances, history, expiry, reversals) |
| `redemption` | Reserve credits against a partner order (orderRef is the idempotency key), confirm through the ledger or cancel; reservations expire on their own and the worker marks them | Done |
| `partnerconfig` | `GET /v1/partner/config` for the SDK: the session's app placements and the publisher's blocked brands from tenancy; credit, caps, SDK floor, theme and cache time from config (one theme for all partners in the pilot) | Done |
| `webhooks` | Signed outbox to partner backends: an admin or the partner (with its API secret) sets an endpoint per publisher and environment, which must be a public address; the worker signs and sends with retries and refuses private addresses at connect time. Events: engagement.verified, credits.issued, credits.redeemed, campaign.paused (pause or end of a serving campaign) and sdk.deprecated (an app on an SDK below `MOBTALE_SDK_DEPRECATED_BELOW`) | Done |
| `payouts` | Admin records money sent to a publisher by its transfer reference; moves what is owed (redeemed credits first, then revenue share) to settlement once per reference, never more than is owed; shows owed and paid out | Done |
| `payoutprofile` | A publisher's bank and tax details for manual payouts (account holder, registered address, account number, IFSC, PAN, optional GSTIN). Only a team owner sets them; every number is checked for shape, sealed with AES-256-GCM under `MOBTALE_PAYOUT_PROFILE_KEY` and bound to its publisher and field, with only its last four characters kept in the clear. The team and Mobtale see them masked; a super admin opens them in full with an audited POST answered with `Cache-Control: no-store`. Every change notifies the publisher's team and Mobtale in the same transaction. Off when no key is set | Done |
| `notices` | Dashboard notifications for a brand, a publisher or Mobtale itself, written in the same transaction as what they tell about (a campaign paused or ended in a publisher's placements, a payout recorded, an app on an outdated SDK), once per event; each user marks all read for themselves alone. Announcements a super admin posts to everyone, brands or publishers | Done |
| `support` | Tickets a brand's or publisher's dashboard users open with Mobtale (subject, topic, messages); super admins see and answer every ticket; a reply moves the ticket to answered (Mobtale) or open (customer), either side closes it, and the other side is told through `notices`. Another owner's ticket reads as not found | Done |
| `reconciliation` | Worker check, read-only, that every verified engagement, reversal and confirmed redemption has exactly the ledger posting it should, and every posting has its record; issues are logged by record id | Done |
| `reporting` | Dashboard routes under `/v1/dashboard`, each scoped by the caller's role on the server: event reports and their CSV export (from the `events` rollups; a brand sees only its campaigns' rows, a publisher only its apps'), a daily campaign funnel (served, impressions, starts, verified, reversed, rejected) with spend and cost per verified engagement worked out on the server, shown to brands and super admins only (`events`, reading deliveries, engagements and the rollups), a brand's campaigns with budget and spend (`campaigns`), and, for publisher users only, their own earnings and payout history (`payouts`), their apps with placements (`tenancy`), the campaigns that target their placements with each one's phase and no brand money (`campaigns`), what their SDKs last sent per app, environment and platform, their ad requests by day and placement (requests, filled, why the rest got none, gigs served), distinct users reached and engaged, and daily active users (users who opened an SDK session, recorded once per app, environment and business day in `sdk_daily_users` and kept as long as events), their share of verified engagements by day, placement and campaign read from the ledger, with earnings per verified engagement and per 1,000 impressions, sales driven by credits (confirmed redemptions by day, with the order totals partners may send when they confirm, the average order and the share paid with credits worked out on the server), and paged lists of their engagements (rejection reasons never shown) and redemptions with any order total (`events`), the brands and advertising categories they block from their apps, picked from a list of brand names (`tenancy`), adding their own apps, placements and API keys and pausing a placement (`tenancy`), and where their webhooks go, with a new signing secret shown once when set (`webhooks`). Publisher changes are written to the audit log like admin ones. No module of its own: each module serves its part and `internal/routes` turns the dashboard user into that module's scope. Retention and lift reports are not built | Partly done |
| `admin` | Dashboard users with roles (super admin, brand, publisher) and hashed tokens; sign-in with email and password (bcrypt), sessions that expire (`MOBTALE_DASHBOARD_SESSION_TTL`) and end on sign-out, password change or disable; ten wrong tries in a row lock an account for 15 minutes; a super admin invites the first owner of a brand or publisher with a one-time code shown once, and owners invite and manage their own team as owner, editor or viewer (viewers only read; the last owner stays); the bootstrap `MOBTALE_ADMIN_TOKEN` acts as a super admin; only super admins use `/v1/admin`; every admin change is written to the audit log before it runs (refused if it cannot be); an emergency stop makes ad requests return no gigs (`PAUSED`) until cleared. Campaign approval is the existing approve action | Done |

## Lifecycle of one gig

1. Brand funds a campaign → `ledger`: brand cash → campaign budget.
2. Mobtale approves it → `campaigns`.
3. User opens Earn in the publisher app → SDK.
4. Publisher backend gets a session token → `session`.
5. Engine picks a gig, signs a `delivery_id` → `decisioning`.
6. Video Poll shown; impression logged → `events`.
7. User watches and answers → `events`.
8. Server verifies the completion → `verification`. Fails → no credits, no charge.
9. One ledger transaction: budget → user credits + publisher payable + Mobtale revenue.
10. App shows the new balance → `credits`.
11. User spends credits at the publisher's checkout.
12. Publisher backend reserves then confirms → `redemption` + `ledger`.
13. Reporting and monthly settlement → `reporting`, worker.
14. Campaign ends (by an admin, or the worker once `endsAt` passes) → the
    budget left goes back to brand cash in the same transaction.

## Money model

Accounts (type, owner): `brand_cash` (may go negative), `campaign_budget`,
`user_credits` (per publisher + user), `publisher_payable`, `redeemed_credits`,
`mobtale_revenue`, `settlement`.

Example, Rs 10 per verified engagement, Rs 4 user reward, publisher share 50%
of the remainder:

| Step | Entries (paise) |
| --- | --- |
| Fund | brand_cash −50000, campaign_budget +50000 |
| Verified engagement | campaign_budget −1000, user_credits +400, publisher_payable +300, mobtale_revenue +300 |
| Redeem | user_credits −400, redeemed_credits +400 |
| Campaign ends with 12000 left | campaign_budget −12000, brand_cash +12000 |
| Pay out (admin records the transfer) | redeemed_credits then publisher_payable down, settlement up |

Guarantees: entries sum to zero; one idempotency key moves money once;
accounts lock in id order so concurrent posts cannot overdraw or deadlock;
ledger rows are append-only; the worker checks integrity every hour.

## Key decisions

| Decision | Why |
| --- | --- |
| Modular monolith | One deployable, one transaction boundary, easy to split later |
| Postgres as source of truth | Transactions and row locks for money; one place to audit |
| WebView-first SDK | One UI for every platform, updates without SDK releases |
| Server-side verification | The client is never trusted for billable events |
| Partner-scoped credits | Simpler liability, privacy, no cross-app identity |
| Contract-first API (OpenAPI) | SDK and backend can be built in parallel |
| Browser access only for SDK routes, by listed origin | The hosted Gig UI calls the API from its own origin (`MOBTALE_BROWSER_ALLOWED_ORIGINS`); partner-secret and admin routes never answer browsers, and no cookies are allowed |
