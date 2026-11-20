DELETE FROM user_permission_overrides WHERE permission_id IN (SELECT id FROM permissions WHERE code IN ('content.import', 'content.read'));
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code IN ('content.import', 'content.read'));
DELETE FROM permissions WHERE code IN ('content.import', 'content.read');
