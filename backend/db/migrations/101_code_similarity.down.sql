-- migrate-lint: allow-destructive removes code-similarity fingerprints and flags added in 101
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code = 'integrity.review');
DELETE FROM permissions WHERE code = 'integrity.review';
DROP VIEW IF EXISTS code_fingerprint_details;
DROP TABLE IF EXISTS similarity_flags;
DROP TABLE IF EXISTS code_fingerprints;
