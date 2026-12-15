-- Peak memory of a practice submission (NULL for rows written before it was recorded), and the
-- index behind the "beats X%" comparison of an accepted run against other solvers.
ALTER TABLE coding_problem_submissions ADD COLUMN memory_kb integer;

CREATE INDEX IF NOT EXISTS coding_problem_submissions_accepted_idx
    ON coding_problem_submissions (problem_id, org_id, language, user_id)
    WHERE status = 'accepted';
