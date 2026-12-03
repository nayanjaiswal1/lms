-- Org learner reports: who may open /org/reports and export it. Held by every
-- tenant_admin, like the other org administration codes.
INSERT INTO permissions (code, name, description, module) VALUES
    ('admin.view_reports', 'View Learner Reports', 'View and export learner progress reports for the organisation', 'admin')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r
CROSS JOIN permissions p
WHERE r.is_system AND r.name = 'tenant_admin' AND p.code = 'admin.view_reports'
ON CONFLICT DO NOTHING;
