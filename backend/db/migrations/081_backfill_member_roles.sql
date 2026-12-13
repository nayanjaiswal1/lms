-- Note: user_roles keeps no record of revoked grants, so a role an admin removed
-- on purpose cannot be told apart from one never granted; it is granted again here.
-- Accounts that joined before authz/sysrole existed, or were created straight in
-- the database, hold an org_members row but no system role, so effective_permissions
-- is empty for them: every permission-gated route answers "insufficient permissions"
-- or 404 (labs, practice problems, paths, diary, org settings, course drafts).
-- Grant each active member the system roles its label maps to, exactly as
-- sysrole.Sync does on sign-up, invite and role change.
INSERT INTO user_roles (user_id, role_id, org_id)
SELECT m.user_id, r.id, m.org_id
FROM org_members m
JOIN (VALUES
        ('owner', 'tenant_admin'), ('owner', 'org_owner'),
        ('admin', 'tenant_admin'),
        ('instructor', 'instructor'),
        ('mentor', 'mentor'),
        ('learner', 'member')
     ) AS label(member_role, role_name) ON label.member_role = m.role
JOIN roles r ON r.name = label.role_name AND r.is_system
WHERE m.status = 'active'
ON CONFLICT DO NOTHING;

-- Every sign-up joins the default organisation as a learner. Staff and seeded
-- accounts that belong to no organisation at all get the same membership, so
-- learner pages work for them instead of returning 404.
INSERT INTO org_members (org_id, user_id, role)
SELECT o.id, u.id, 'learner'
FROM users u
JOIN organizations o ON o.id = '00000000-0000-0000-0000-000000000001'
WHERE u.status = 'active'
  AND NOT EXISTS (SELECT 1 FROM org_members m WHERE m.user_id = u.id AND m.status <> 'removed')
ON CONFLICT DO NOTHING;

INSERT INTO user_roles (user_id, role_id, org_id)
SELECT m.user_id, r.id, m.org_id
FROM org_members m
JOIN roles r ON r.name = 'member' AND r.is_system
WHERE m.org_id = '00000000-0000-0000-0000-000000000001' AND m.role = 'learner' AND m.status = 'active'
ON CONFLICT DO NOTHING;
