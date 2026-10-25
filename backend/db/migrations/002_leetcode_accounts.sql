-- A user's linked LeetCode username. Solved problems are imported into user_problem_progress
-- (topic_tag = LeetCode slug), so every sheet containing them shows them done. The session cookie
-- used by a full import is never stored: only the username it proved.
CREATE TABLE leetcode_accounts (
    user_id uuid NOT NULL,
    username text NOT NULL,
    linked_at timestamp with time zone DEFAULT now() NOT NULL,
    last_synced_at timestamp with time zone,
    last_full_import_at timestamp with time zone,
    last_marked integer DEFAULT 0 NOT NULL,
    last_error text,
    CONSTRAINT leetcode_accounts_username_check CHECK ((username ~ '^[A-Za-z0-9._-]{1,40}$')),
    CONSTRAINT leetcode_accounts_pkey PRIMARY KEY (user_id),
    CONSTRAINT leetcode_accounts_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
-- The auto-sync job picks the stalest accounts first.
CREATE INDEX idx_leetcode_accounts_synced ON leetcode_accounts USING btree (last_synced_at NULLS FIRST);
