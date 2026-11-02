-- Bytes of the stored upload, so a per-user storage quota can be enforced.
-- Rows created before this migration count as 0 (their blobs predate the quota).
ALTER TABLE captures
    ADD COLUMN size_bytes bigint NOT NULL DEFAULT 0 CHECK (size_bytes >= 0);
