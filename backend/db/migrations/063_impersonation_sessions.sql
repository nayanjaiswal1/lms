-- Read-only "view as user" sessions for platform support. One row per session:
-- the cookie carries only the row id, and every request re-checks the row, so
-- ending a session (or its expiry) takes effect on the next request.
CREATE TABLE impersonation_sessions (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_user_id  uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    target_user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reason         text NOT NULL CHECK (length(btrim(reason)) BETWEEN 1 AND 500),
    started_at     timestamptz NOT NULL DEFAULT now(),
    expires_at     timestamptz NOT NULL,
    ended_at       timestamptz,
    CONSTRAINT impersonation_not_self CHECK (actor_user_id <> target_user_id),
    CONSTRAINT impersonation_expiry_after_start CHECK (expires_at > started_at)
);

-- A staff member views one account at a time.
CREATE UNIQUE INDEX idx_impersonation_one_open_per_actor ON impersonation_sessions (actor_user_id) WHERE ended_at IS NULL;
-- "Who looked at my account" in the user's security settings, newest first.
CREATE INDEX idx_impersonation_target ON impersonation_sessions (target_user_id, started_at DESC, id DESC);
