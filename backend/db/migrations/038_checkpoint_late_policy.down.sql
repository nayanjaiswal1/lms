ALTER TABLE project_team_checkpoints
    DROP COLUMN late_penalty_applied_percent,
    DROP COLUMN raw_score;
ALTER TABLE project_checkpoints
    DROP COLUMN late_penalty_percent,
    DROP COLUMN allow_late;
