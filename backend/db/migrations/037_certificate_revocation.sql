-- Revocation keeps the row (and its cert_uuid) so public verification can say
-- "revoked" instead of 404; the reason is recorded but not exposed publicly.
ALTER TABLE certificates
    ADD COLUMN revoked_at timestamp with time zone,
    ADD COLUMN revoked_by uuid REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN revoked_reason text,
    ADD CONSTRAINT certificates_revocation_check CHECK (
        (revoked_at IS NULL AND revoked_reason IS NULL)
        OR (revoked_at IS NOT NULL AND char_length(revoked_reason) BETWEEN 1 AND 500));
