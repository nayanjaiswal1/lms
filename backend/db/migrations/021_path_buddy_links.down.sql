CREATE TABLE path_buddy_invites (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    buddy_id uuid NOT NULL REFERENCES path_buddies(id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL DEFAULT now() + interval '7 days',
    used_at timestamptz
);
CREATE INDEX path_buddy_invites_buddy_idx ON path_buddy_invites (buddy_id);
DROP TABLE IF EXISTS path_buddy_links;
