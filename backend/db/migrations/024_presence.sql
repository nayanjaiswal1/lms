-- 024_presence.sql
-- Anonymous community stats for public subjects (generic: kind + ref, e.g. a public path).
-- No personal data: a guest is a random signed id, never an IP or account.

-- One row per guest per subject. bucket: 1 = up to 24%, 2 = 25-49%, 3 = 50-74%, 4 = 75-99%, 5 = done.
CREATE TABLE presence_learners (
    kind        text        NOT NULL,
    subject_id  text        NOT NULL,
    visitor_key text        NOT NULL,
    bucket      smallint    NOT NULL CHECK (bucket BETWEEN 1 AND 5),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (kind, subject_id, visitor_key)
);
CREATE INDEX presence_learners_updated_idx ON presence_learners (updated_at);

-- The snapshot the public page shows. No row = hidden (fewer learners than the privacy threshold).
CREATE TABLE presence_stats (
    kind            text        NOT NULL,
    subject_id      text        NOT NULL,
    visitors_month  integer     NOT NULL,
    learners        integer     NOT NULL,
    active_7d       integer     NOT NULL,
    median_progress integer     NOT NULL,
    buckets         jsonb       NOT NULL,
    updated_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (kind, subject_id)
);

-- Unique visitors per UTC day and per calendar month (month = union of its days, not their sum). Kept long term.
CREATE TABLE presence_visitor_history (
    kind         text    NOT NULL,
    subject_id   text    NOT NULL,
    period       text    NOT NULL CHECK (period IN ('day', 'month')),
    period_start date    NOT NULL,
    visitors     integer NOT NULL,
    PRIMARY KEY (kind, subject_id, period, period_start)
);
