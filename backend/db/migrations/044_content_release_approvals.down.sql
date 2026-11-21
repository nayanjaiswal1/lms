DELETE FROM user_permission_overrides WHERE permission_id IN (SELECT id FROM permissions WHERE code = 'content.approve');
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code = 'content.approve');
DELETE FROM permissions WHERE code = 'content.approve';
DROP TABLE IF EXISTS content_release_approval_events;
DROP FUNCTION IF EXISTS content_release_approval_events_append_only();
DROP TABLE IF EXISTS content_release_approvals;
DROP FUNCTION IF EXISTS content_release_approvals_bind();
ALTER TABLE org_settings DROP COLUMN IF EXISTS content_approval;
