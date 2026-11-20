-- Late-submission policy per checkpoint. Defaults keep today's behaviour
-- (late allowed, no penalty) for existing rows.
ALTER TABLE project_checkpoints
    ADD COLUMN allow_late boolean NOT NULL DEFAULT true,
    ADD COLUMN late_penalty_percent integer NOT NULL DEFAULT 0,
    ADD CONSTRAINT project_checkpoints_late_penalty_check CHECK (late_penalty_percent BETWEEN 0 AND 100);

-- score stays the final (penalised) score; raw_score is what the grader gave.
-- The penalty is computed once, at grading time, from raw_score.
ALTER TABLE project_team_checkpoints
    ADD COLUMN raw_score numeric(6,2),
    ADD COLUMN late_penalty_applied_percent integer NOT NULL DEFAULT 0,
    ADD CONSTRAINT project_team_checkpoints_raw_score_check CHECK (raw_score IS NULL OR (raw_score >= 0 AND raw_score <= 100)),
    ADD CONSTRAINT project_team_checkpoints_penalty_applied_check CHECK (late_penalty_applied_percent BETWEEN 0 AND 100);

UPDATE project_team_checkpoints SET raw_score = score WHERE score IS NOT NULL;
