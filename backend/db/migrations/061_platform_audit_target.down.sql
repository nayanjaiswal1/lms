DROP INDEX IF EXISTS idx_platform_audit_logs_target;
DROP INDEX IF EXISTS idx_platform_audit_logs_action;
DROP INDEX IF EXISTS idx_platform_audit_logs_actor;
DROP INDEX IF EXISTS idx_platform_audit_logs_created;
ALTER TABLE platform_audit_logs DROP COLUMN IF EXISTS target_id, DROP COLUMN IF EXISTS target_type;
