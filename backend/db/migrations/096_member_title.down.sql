-- migrate-lint: allow-destructive drops the display-title column added in 096; titles are labels only
ALTER TABLE org_members DROP COLUMN IF EXISTS title;
