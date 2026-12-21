-- A brand's or publisher's dashboard users open tickets; Mobtale's super
-- admins answer them. Each reply moves the ticket to answered (Mobtale) or
-- open (the customer); either side may close it.
CREATE TABLE support_tickets (
    id          TEXT PRIMARY KEY,
    owner_kind  TEXT NOT NULL CHECK (owner_kind IN ('publisher', 'brand')),
    owner_id    TEXT NOT NULL,
    opened_by   TEXT NOT NULL,
    subject     TEXT NOT NULL,
    topic       TEXT NOT NULL CHECK (topic IN ('integration', 'payments', 'campaigns', 'account', 'other')),
    status      TEXT NOT NULL CHECK (status IN ('open', 'answered', 'closed')),
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL
);

CREATE INDEX support_tickets_owner_recent ON support_tickets (owner_kind, owner_id, updated_at DESC, id DESC);
CREATE INDEX support_tickets_recent ON support_tickets (updated_at DESC, id DESC);

CREATE TABLE support_messages (
    id            TEXT PRIMARY KEY,
    ticket_id     TEXT NOT NULL REFERENCES support_tickets (id),
    author_id     TEXT NOT NULL,
    author_name   TEXT NOT NULL,
    from_mobtale  BOOLEAN NOT NULL,
    body          TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL
);

CREATE INDEX support_messages_ticket ON support_messages (ticket_id, created_at, id);
