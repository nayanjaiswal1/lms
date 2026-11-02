DELETE FROM user_roles WHERE role_id IN (SELECT id FROM roles WHERE name = 'org_owner' AND is_system);
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code = 'admin.manage_security');
DELETE FROM roles WHERE name = 'org_owner' AND is_system;
DELETE FROM permissions WHERE code = 'admin.manage_security';
ALTER TABLE permissions DROP COLUMN owner_only;
