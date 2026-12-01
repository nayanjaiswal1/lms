-- Anonymous hiring candidates have no attempt_answers rows; their raw answers are kept on the attempt.
ALTER TABLE assessment_attempts ADD COLUMN IF NOT EXISTS answers jsonb;
