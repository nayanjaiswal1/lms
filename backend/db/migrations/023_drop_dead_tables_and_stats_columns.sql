-- migrate-lint: allow-destructive drops project_tasks and unused user_stats columns; no code reads them after this PR
-- project_tasks is an unused orphan (superseded by workspace work_items); user_stats counters below were never written.
DROP TABLE IF EXISTS project_tasks;
ALTER TABLE user_stats
    DROP COLUMN IF EXISTS problems_solved,
    DROP COLUMN IF EXISTS certificates_earned,
    DROP COLUMN IF EXISTS tests_attempted,
    DROP COLUMN IF EXISTS tests_passed,
    DROP COLUMN IF EXISTS learning_hours,
    DROP COLUMN IF EXISTS roadmaps_completed;
