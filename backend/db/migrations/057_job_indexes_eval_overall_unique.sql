-- The claim query counts an org's running jobs; the retention purge scans finished ones.
CREATE INDEX idx_jobs_running_org ON jobs (org_id) WHERE status = 'running';
CREATE INDEX idx_jobs_finished ON jobs (updated_at) WHERE status IN ('success', 'cancelled', 'dead');

-- UNIQUE (attempt_id, question_id, scope) does not cover the overall row (question_id
-- is NULL), so a retried evaluation could add a second one. Keep the first.
DELETE FROM interview_evaluations a
 USING interview_evaluations b
 WHERE a.question_id IS NULL AND b.question_id IS NULL
   AND a.attempt_id = b.attempt_id AND a.scope = b.scope
   AND (a.created_at, a.id) > (b.created_at, b.id);
CREATE UNIQUE INDEX ux_interview_evals_overall ON interview_evaluations (attempt_id, scope) WHERE question_id IS NULL;
