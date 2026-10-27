-- ═════════════════════════════════════════════════════════════════════════
-- Migration 003 — enrollment_archive (rollback)
-- ═════════════════════════════════════════════════════════════════════════

ALTER TABLE enrollments DROP COLUMN IF EXISTS archived_at;
