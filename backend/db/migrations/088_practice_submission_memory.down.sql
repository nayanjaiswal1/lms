-- migrate-lint: allow-destructive rolls back the column added in the up migration
DROP INDEX IF EXISTS coding_problem_submissions_accepted_idx;
ALTER TABLE coding_problem_submissions DROP COLUMN IF EXISTS memory_kb;
