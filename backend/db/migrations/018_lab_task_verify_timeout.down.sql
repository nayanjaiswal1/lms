-- 018_lab_task_verify_timeout.down.sql
ALTER TABLE lab_task_version_items DROP COLUMN verify_timeout_seconds;
ALTER TABLE lab_tasks DROP COLUMN verify_timeout_seconds;
