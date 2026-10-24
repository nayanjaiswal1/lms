-- 020_problem_no_revision.sql
-- "No revision needed": the user opts a solved problem out of revising. It keeps its history and
-- never comes due; clearing the flag resumes the schedule from the latest milestone.
ALTER TABLE user_problem_progress ADD COLUMN no_revision boolean NOT NULL DEFAULT false;
