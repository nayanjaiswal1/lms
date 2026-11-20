ALTER TABLE certificates
    DROP CONSTRAINT IF EXISTS certificates_revocation_check,
    DROP COLUMN IF EXISTS revoked_at,
    DROP COLUMN IF EXISTS revoked_by,
    DROP COLUMN IF EXISTS revoked_reason;
