-- 0001_ledger.sql
-- Double-entry ledger. All amounts are integer paise (or the smallest unit of
-- the account's currency). Only the ledger package writes these tables.

CREATE TABLE ledger_accounts (
    id             BIGSERIAL PRIMARY KEY,
    -- What the account is for, e.g. user_credits, campaign_budget,
    -- publisher_payable, mobtale_revenue, brand_cash.
    type           TEXT        NOT NULL,
    -- Who owns it, e.g. "pub_123:user_ref_abc", "cmp_42", "pub_123".
    owner_ref      TEXT        NOT NULL,
    currency       CHAR(3)     NOT NULL DEFAULT 'INR',
    -- Cached balance. Ledger entries are the source of truth; the nightly
    -- integrity check compares the two.
    balance        BIGINT      NOT NULL DEFAULT 0,
    -- External/funding accounts (e.g. brand_cash) may go negative.
    -- User and budget accounts may not.
    allow_negative BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (type, owner_ref, currency)
);

CREATE TABLE ledger_transactions (
    id              BIGSERIAL PRIMARY KEY,
    kind            TEXT        NOT NULL,
    -- Unique per business operation, e.g. "complete:eng_123",
    -- "redeem:pub_1:ord_9". Retries with the same key never move money twice.
    idempotency_key TEXT        NOT NULL UNIQUE,
    -- Hash of the entries, so a reused key with different entries is rejected.
    request_hash    TEXT        NOT NULL,
    metadata        JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE ledger_entries (
    id             BIGSERIAL PRIMARY KEY,
    transaction_id BIGINT      NOT NULL REFERENCES ledger_transactions (id),
    account_id     BIGINT      NOT NULL REFERENCES ledger_accounts (id),
    amount         BIGINT      NOT NULL CHECK (amount <> 0),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ledger_entries_account_idx ON ledger_entries (account_id, id);
CREATE INDEX ledger_entries_transaction_idx ON ledger_entries (transaction_id);

-- The ledger is append-only: block updates and deletes on transactions and entries.
CREATE FUNCTION ledger_append_only() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'ledger tables are append-only (% on %)', TG_OP, TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER ledger_transactions_append_only
    BEFORE UPDATE OR DELETE ON ledger_transactions
    FOR EACH ROW EXECUTE FUNCTION ledger_append_only();

CREATE TRIGGER ledger_entries_append_only
    BEFORE UPDATE OR DELETE ON ledger_entries
    FOR EACH ROW EXECUTE FUNCTION ledger_append_only();
