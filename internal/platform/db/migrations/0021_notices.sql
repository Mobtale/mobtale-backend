-- Notifications go to a publisher's, a brand's or Mobtale's own dashboard
-- users. Each user's unread count is what arrived after the time they last
-- marked all read.
CREATE TABLE notifications (
    id          TEXT PRIMARY KEY,
    owner_kind  TEXT NOT NULL CHECK (owner_kind IN ('publisher', 'brand', 'mobtale')),
    owner_id    TEXT NOT NULL DEFAULT '',
    kind        TEXT NOT NULL,
    title       TEXT NOT NULL,
    body        TEXT NOT NULL,
    link        TEXT NOT NULL DEFAULT '',
    dedupe_key  TEXT NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX notifications_owner_newest ON notifications (owner_kind, owner_id, created_at DESC, id DESC);

CREATE TABLE notifications_seen (
    user_id       TEXT PRIMARY KEY,
    seen_through  TIMESTAMPTZ NOT NULL
);

-- Announcements are Mobtale's own posts to everyone, brands or publishers.
CREATE TABLE announcements (
    id          TEXT PRIMARY KEY,
    audience    TEXT NOT NULL CHECK (audience IN ('everyone', 'brands', 'publishers')),
    title       TEXT NOT NULL,
    body        TEXT NOT NULL,
    posted_by   TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX announcements_newest ON announcements (created_at DESC, id DESC);
