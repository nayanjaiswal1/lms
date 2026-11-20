-- Content pipeline M5c: permission codes for the tenant bundle-import API.
-- content.import = ingest, verify, pin, yank; content.read = list releases.
-- Granted to tenant_admin (owner/admin labels map to it); org_owner stacks on top.
INSERT INTO permissions (code, name, description, module) VALUES
    ('content.import', 'Import Content Bundles', 'Upload, verify, pin and yank course content releases', 'content'),
    ('content.read', 'View Content Releases', 'List the content releases of the organisation', 'content')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r
CROSS JOIN permissions p
WHERE r.is_system AND r.name = 'tenant_admin' AND p.code IN ('content.import', 'content.read')
ON CONFLICT DO NOTHING;
