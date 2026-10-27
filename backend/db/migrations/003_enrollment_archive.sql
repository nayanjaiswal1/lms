-- ═════════════════════════════════════════════════════════════════════════
-- Migration 003 — enrollment_archive
-- ═════════════════════════════════════════════════════════════════════════

-- A learner can hide an enrolled course from My Courses without losing access or progress.
ALTER TABLE enrollments ADD COLUMN archived_at timestamp with time zone;
