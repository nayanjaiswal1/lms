DROP TRIGGER IF EXISTS lab_task_versions_default_config ON lab_task_versions;
DROP FUNCTION IF EXISTS lab_task_versions_default_config();
ALTER TABLE lab_task_versions
    DROP COLUMN IF EXISTS environment,
    DROP COLUMN IF EXISTS setup_script,
    DROP COLUMN IF EXISTS run_script,
    DROP COLUMN IF EXISTS max_duration,
    DROP COLUMN IF EXISTS max_resets,
    DROP COLUMN IF EXISTS preview_port,
    DROP COLUMN IF EXISTS hint_penalty_pct,
    DROP COLUMN IF EXISTS workspace_layout;
