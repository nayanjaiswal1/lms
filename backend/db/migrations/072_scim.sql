-- SCIM 2.0 provisioning (RFC 7643/7644) for one org's identity provider.
--
-- scim_tokens: the bearer token the IdP presents. Only the SHA-256 of the token
-- is stored (it is 256 bits of randomness, so a plain hash is enough); token_prefix
-- is the first characters, shown so an owner can tell which token is live. The
-- partial unique index allows one live token per org, which makes rotate
-- (revoke + create in one transaction) atomic.
--
-- org_members.scim_external_id / groups.scim_external_id: the IdP's own id for
-- the record (SCIM externalId). The SCIM resource id is the org_members.id /
-- groups.id, which is already unique and scoped to one org.

CREATE TABLE scim_tokens (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    token_hash   text NOT NULL CONSTRAINT scim_tokens_hash_key UNIQUE,
    token_prefix text NOT NULL,
    created_by   uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    revoked_at   timestamptz
);

CREATE UNIQUE INDEX scim_tokens_one_live ON scim_tokens (org_id) WHERE revoked_at IS NULL;

ALTER TABLE org_members ADD COLUMN scim_external_id text
    CONSTRAINT org_members_scim_external_id_check CHECK (scim_external_id IS NULL OR length(scim_external_id) BETWEEN 1 AND 255);
CREATE UNIQUE INDEX org_members_scim_external ON org_members (org_id, scim_external_id) WHERE scim_external_id IS NOT NULL;

ALTER TABLE groups ADD COLUMN scim_external_id text
    CONSTRAINT groups_scim_external_id_check CHECK (scim_external_id IS NULL OR length(scim_external_id) BETWEEN 1 AND 255);
CREATE UNIQUE INDEX groups_scim_external ON groups (org_id, scim_external_id) WHERE scim_external_id IS NOT NULL;
