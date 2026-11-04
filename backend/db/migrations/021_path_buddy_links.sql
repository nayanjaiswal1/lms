-- A path member can switch on one reusable join link. Anyone in the org who opens it sends a request (a
-- path_buddies row, status 'pending'); the owner accepts or declines it. Switching the link off deletes the row.
-- The token is stored as is so the owner can copy the same link again; it only lets a signed-in org member
-- ask to join, it never grants access by itself.
CREATE TABLE path_buddy_links (
    path_id uuid NOT NULL REFERENCES paths(id) ON DELETE CASCADE,
    owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    token text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (path_id, owner_id)
);

-- migrate-lint: allow-destructive path_buddy_invites ships in 020 in this same PR, so it never existed on master or in production; no running pod reads it.
-- Single-use invites are replaced by the link above; open ones can no longer be redeemed.
UPDATE path_buddies SET status = 'cancelled', responded_at = now() WHERE status = 'pending' AND invitee_id IS NULL;
DROP TABLE path_buddy_invites;
