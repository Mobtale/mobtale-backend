-- 0013_publisher_payouts.sql
-- Money Mobtale sent a publisher for what its users earned. Each payout
-- names the publisher's own reference for the transfer (a bank or UPI
-- reference), so recording the same transfer twice moves money once. The
-- ledger holds the movement, publisher_payable to settlement, under the key
-- payout:<publisher_id>:<payout_ref>, in the same transaction as the row.

CREATE TABLE publisher_payouts (
    id           TEXT        PRIMARY KEY,
    publisher_id TEXT        NOT NULL REFERENCES publishers (id),
    payout_ref   TEXT        NOT NULL CHECK (char_length(payout_ref) BETWEEN 1 AND 128),
    amount_paise BIGINT      NOT NULL CHECK (amount_paise > 0),
    created_at   TIMESTAMPTZ NOT NULL,
    UNIQUE (publisher_id, payout_ref)
);
