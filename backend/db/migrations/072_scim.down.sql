DROP INDEX IF EXISTS groups_scim_external;
ALTER TABLE groups DROP COLUMN IF EXISTS scim_external_id;
DROP INDEX IF EXISTS org_members_scim_external;
ALTER TABLE org_members DROP COLUMN IF EXISTS scim_external_id;
DROP TABLE IF EXISTS scim_tokens;
