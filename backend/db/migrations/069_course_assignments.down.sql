DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code = 'admin.manage_assignments');
DELETE FROM permissions WHERE code = 'admin.manage_assignments';
DROP INDEX IF EXISTS idx_content_assignments_due;
DROP INDEX IF EXISTS idx_content_assignments_org;
ALTER TABLE content_assignments DROP COLUMN IF EXISTS remind_days_before, DROP COLUMN IF EXISTS org_id;
