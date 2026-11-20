-- Content pipeline F2: a lab session's runtime config (image, scripts, limits)
-- is part of the immutable task version it pins, so re-activating a newer
-- release never changes a running session. lab_definitions keeps the
-- "current/published" copy; session paths read these columns instead.

ALTER TABLE lab_task_versions
    ADD COLUMN environment text,
    ADD COLUMN setup_script text,
    ADD COLUMN run_script text,
    ADD COLUMN max_duration integer,
    ADD COLUMN max_resets integer,
    ADD COLUMN preview_port integer,
    ADD COLUMN hint_penalty_pct integer,
    ADD COLUMN workspace_layout text;

-- Existing versions: the lab's current values are the best record there is
-- (legacy labs only ever had one live copy, so behaviour is unchanged).
UPDATE lab_task_versions v
SET environment = l.environment, setup_script = l.setup_script, run_script = l.run_script,
    max_duration = l.max_duration, max_resets = l.max_resets, preview_port = l.preview_port,
    hint_penalty_pct = l.hint_penalty_pct, workspace_layout = l.workspace_layout
FROM lab_definitions l
WHERE l.id = v.lab_id;

-- migrate-lint: allow-destructive columns were added and fully backfilled in this same migration, so SET NOT NULL cannot fail or block writers
ALTER TABLE lab_task_versions
    ALTER COLUMN environment SET NOT NULL,
    ALTER COLUMN max_duration SET NOT NULL,
    ALTER COLUMN max_resets SET NOT NULL,
    ALTER COLUMN preview_port SET NOT NULL,
    ALTER COLUMN hint_penalty_pct SET NOT NULL,
    ALTER COLUMN workspace_layout SET NOT NULL;

-- A version inserted without config (every pre-existing insert site) takes the
-- lab's values at insert time; environment NULL is the "unset" marker, since
-- setup_script/run_script are legitimately NULL.
CREATE FUNCTION lab_task_versions_default_config() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.environment IS NULL THEN
        SELECT l.environment, l.setup_script, l.run_script, l.max_duration, l.max_resets,
               l.preview_port, l.hint_penalty_pct, l.workspace_layout
          INTO NEW.environment, NEW.setup_script, NEW.run_script, NEW.max_duration, NEW.max_resets,
               NEW.preview_port, NEW.hint_penalty_pct, NEW.workspace_layout
          FROM lab_definitions l WHERE l.id = NEW.lab_id;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER lab_task_versions_default_config BEFORE INSERT ON lab_task_versions
    FOR EACH ROW EXECUTE FUNCTION lab_task_versions_default_config();
