-- Study buddies: two members of the same org pair up on one path. Notes are shared only per side, on consent.
CREATE TABLE path_buddies (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    path_id uuid NOT NULL REFERENCES paths(id) ON DELETE CASCADE,
    inviter_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    invitee_id uuid REFERENCES users(id) ON DELETE CASCADE,
    status text NOT NULL DEFAULT 'pending',
    inviter_shares_notes boolean NOT NULL DEFAULT false,
    invitee_shares_notes boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    responded_at timestamptz,
    CONSTRAINT path_buddies_status_check CHECK (status IN ('pending', 'accepted', 'declined', 'cancelled', 'revoked')),
    CONSTRAINT path_buddies_distinct_check CHECK (inviter_id <> invitee_id),
    CONSTRAINT path_buddies_accepted_has_invitee CHECK (status <> 'accepted' OR invitee_id IS NOT NULL)
);

-- invitee_id stays NULL on a link invite until someone accepts it; one live pair per path and unordered user pair.
CREATE UNIQUE INDEX path_buddies_live_pair_idx
    ON path_buddies (path_id, LEAST(inviter_id, invitee_id), GREATEST(inviter_id, invitee_id))
    WHERE status IN ('pending', 'accepted') AND invitee_id IS NOT NULL;
CREATE INDEX path_buddies_inviter_idx ON path_buddies (inviter_id, path_id);
CREATE INDEX path_buddies_invitee_idx ON path_buddies (invitee_id, path_id) WHERE invitee_id IS NOT NULL;

-- Only the SHA-256 of the invite token is stored; it is single-use and expires after 7 days.
CREATE TABLE path_buddy_invites (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    buddy_id uuid NOT NULL REFERENCES path_buddies(id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL DEFAULT now() + interval '7 days',
    used_at timestamptz
);
CREATE INDEX path_buddy_invites_buddy_idx ON path_buddy_invites (buddy_id);
