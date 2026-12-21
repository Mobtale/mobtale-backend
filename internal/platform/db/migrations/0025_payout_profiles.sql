-- A publisher's bank and tax details for manual payouts. The numbers are
-- sealed with AES-256-GCM under the key named by key_version; only their last
-- characters are kept in the clear, to show them masked.
CREATE TABLE payout_profiles (
    publisher_id          TEXT        PRIMARY KEY REFERENCES publishers (id),
    account_holder_name   TEXT        NOT NULL CHECK (char_length(account_holder_name) BETWEEN 2 AND 120),
    registered_address    TEXT        NOT NULL CHECK (char_length(registered_address) BETWEEN 10 AND 300),
    account_number_sealed BYTEA       NOT NULL,
    account_last4         TEXT        NOT NULL CHECK (account_last4 ~ '^[0-9]{4}$'),
    ifsc                  TEXT        NOT NULL CHECK (ifsc ~ '^[A-Z]{4}0[A-Z0-9]{6}$'),
    pan_sealed            BYTEA       NOT NULL,
    pan_last4             TEXT        NOT NULL CHECK (char_length(pan_last4) = 4),
    gstin_sealed          BYTEA,
    gstin_last4           TEXT        CHECK (char_length(gstin_last4) = 4),
    key_version           SMALLINT    NOT NULL CHECK (key_version > 0),
    updated_at            TIMESTAMPTZ NOT NULL,
    updated_by            TEXT        NOT NULL REFERENCES dashboard_users (id),
    CHECK ((gstin_sealed IS NULL) = (gstin_last4 IS NULL))
);
