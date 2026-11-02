INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
 WHERE r.name = 'member' AND r.org_id IS NULL AND p.code IN ('content.wiki', 'projects.view')
ON CONFLICT DO NOTHING;
