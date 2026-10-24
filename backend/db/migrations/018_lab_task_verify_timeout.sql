-- 018_lab_task_verify_timeout.sql
-- Optional per-task cap on the verification exec. NULL = the platform default
-- (labs.DefaultVerifyTimeoutSeconds, 10 s). A task that has to run a real
-- workflow (push, wait for CI, check the result) raises it, up to 120 s.
ALTER TABLE lab_tasks
    ADD COLUMN verify_timeout_seconds integer
    CONSTRAINT lab_tasks_verify_timeout_check CHECK (verify_timeout_seconds BETWEEN 1 AND 120);
ALTER TABLE lab_task_version_items
    ADD COLUMN verify_timeout_seconds integer
    CONSTRAINT lab_task_version_items_verify_timeout_check CHECK (verify_timeout_seconds BETWEEN 1 AND 120);
