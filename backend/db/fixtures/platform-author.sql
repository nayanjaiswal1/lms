-- Production-safe author for platform course content (the *.generated.sql fixtures
-- set creator_id to this user). Unlike dev_seed.sql it has no password, so nobody
-- can sign in as it; it only owns the content. Not embedded in the server binary:
-- scripts/db-seed-courses.sh loads it before the course fixtures.
-- Idempotent: ON CONFLICT DO NOTHING.
INSERT INTO users (id, email, name, password_hash, platform_role, email_verified)
VALUES (
  '00000000-0000-0000-0000-000000000012',
  'platform-author@mindforge.invalid',
  'MindForge',
  NULL,
  'user',
  true
)
ON CONFLICT DO NOTHING;

INSERT INTO org_members (id, org_id, user_id, role)
VALUES (
  '00000000-0000-0000-0000-000000000022',
  '00000000-0000-0000-0000-000000000001',
  '00000000-0000-0000-0000-000000000012',
  'instructor'
)
ON CONFLICT (org_id, user_id) DO NOTHING;
