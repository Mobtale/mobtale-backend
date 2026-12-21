-- Dashboard users can sign in with an email and a password. Mobtale invites
-- the first owner of a brand or publisher, and owners invite their team. An
-- invite code is shown once and only its hash is kept; the person types it
-- with their email to set a password. Token users keep working as before.
ALTER TABLE dashboard_users
    ADD COLUMN email             TEXT,
    ADD COLUMN password_hash     TEXT,
    ADD COLUMN team_role         TEXT NOT NULL DEFAULT 'owner' CHECK (team_role IN ('owner', 'editor', 'viewer')),
    ADD COLUMN invite_code_hash  TEXT,
    ADD COLUMN invite_expires_at TIMESTAMPTZ,
    ADD COLUMN invited_by        TEXT,
    ADD COLUMN failed_sign_ins   INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN locked_until      TIMESTAMPTZ,
    ALTER COLUMN token_hash DROP NOT NULL,
    ALTER COLUMN token_prefix DROP NOT NULL,
    ADD CHECK (token_hash IS NOT NULL OR email IS NOT NULL);

CREATE UNIQUE INDEX dashboard_users_email_key ON dashboard_users (email) WHERE email IS NOT NULL;
CREATE INDEX dashboard_users_brand_team ON dashboard_users (brand_id) WHERE brand_id IS NOT NULL;
CREATE INDEX dashboard_users_publisher_team ON dashboard_users (publisher_id) WHERE publisher_id IS NOT NULL;

-- A signed-in session. Only the token's hash is kept; it stops working when
-- it expires, on sign-out, or when the user is disabled.
CREATE TABLE dashboard_sessions (
    token_hash  TEXT        PRIMARY KEY,
    user_id     TEXT        NOT NULL REFERENCES dashboard_users (id),
    created_at  TIMESTAMPTZ NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL
);

CREATE INDEX dashboard_sessions_user ON dashboard_sessions (user_id);
