-- Per-user page visit counts behind the top-bar finder's "Recent" and "Most visited" lists. One row per
-- (user, nav destination); the repo keeps only the 50 most recent per user, so the table stays bounded.
CREATE TABLE user_page_visits (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    path text NOT NULL,
    visit_count integer NOT NULL DEFAULT 0,
    last_visited_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, path)
);
CREATE INDEX idx_user_page_visits_recent ON user_page_visits (user_id, last_visited_at DESC);
