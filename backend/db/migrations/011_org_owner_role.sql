-- Owner-only organisation security: domains, sign-in/auth config, AI connector
-- and activation move off admin.manage_org (held by every tenant_admin) onto
-- admin.manage_security, granted only through the org_owner system role.
-- org_owner is label-driven (org_members.role = 'owner', see authz/sysrole) and
-- is held on top of tenant_admin, so an owner keeps every admin permission.

-- owner_only marks permissions that confer administrative power: only an owner
-- may hand them out (as a role, a custom role or a per-user override), so an
-- admin cannot mint a peer admin. Read by authz.AdminService, not hardcoded.
ALTER TABLE permissions ADD COLUMN owner_only boolean NOT NULL DEFAULT false;

INSERT INTO permissions (code, name, description, module, owner_only)
VALUES ('admin.manage_security', 'Manage Organisation Security',
        'Domains, sign-in and AI connector settings, and organisation activation; owners only', 'admin', true)
ON CONFLICT (code) DO NOTHING;

UPDATE permissions SET owner_only = true
WHERE code IN ('admin.manage_members', 'admin.manage_roles', 'admin.manage_permissions', 'admin.manage_org');

INSERT INTO roles (name, description, is_system, is_editable)
VALUES ('org_owner', 'Organisation owner — security settings on top of tenant_admin', true, false)
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.name = 'org_owner' AND r.is_system AND p.code = 'admin.manage_security'
ON CONFLICT DO NOTHING;

INSERT INTO user_roles (user_id, role_id, org_id)
SELECT m.user_id, r.id, m.org_id
FROM org_members m, roles r
WHERE m.role = 'owner' AND m.status <> 'removed' AND r.name = 'org_owner' AND r.is_system
ON CONFLICT DO NOTHING;
