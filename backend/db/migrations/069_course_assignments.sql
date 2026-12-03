-- Course and path assignments with due dates.
--
-- content_assignments already holds group/user assignments (assessments, group
-- courses). It gains the owning org (so the admin list, the overdue job and
-- tenant isolation do not have to infer it from the assignee) and the number of
-- days before the due date a learner is reminded.
ALTER TABLE content_assignments
    ADD COLUMN org_id uuid REFERENCES organizations(id) ON DELETE CASCADE,
    ADD COLUMN remind_days_before smallint NOT NULL DEFAULT 3
        CONSTRAINT content_assignments_remind_days_check CHECK (remind_days_before BETWEEN 0 AND 30);

UPDATE content_assignments ca SET org_id = COALESCE(
    CASE ca.content_type
        WHEN 'course'     THEN (SELECT org_id FROM courses     WHERE id = ca.content_id)
        WHEN 'path'       THEN (SELECT org_id FROM paths       WHERE id = ca.content_id)
        WHEN 'assessment' THEN (SELECT org_id FROM assessments WHERE id = ca.content_id)
    END,
    (SELECT org_id FROM groups WHERE id = ca.assignee_id AND ca.assignee_type = 'group'));

CREATE INDEX idx_content_assignments_org ON content_assignments (org_id, assigned_at DESC, id DESC)
    WHERE content_type IN ('course', 'path');
CREATE INDEX idx_content_assignments_due ON content_assignments (due_at)
    WHERE due_at IS NOT NULL AND content_type IN ('course', 'path');

-- Who may assign courses and paths and read the assignment reports. Held by
-- every tenant_admin (and so by org_owner, which sits on top of it).
INSERT INTO permissions (code, name, description, module) VALUES
    ('admin.manage_assignments', 'Manage Assignments', 'Assign courses and paths to groups or people with due dates and track completion', 'admin')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r
CROSS JOIN permissions p
WHERE r.is_system AND r.name = 'tenant_admin' AND p.code = 'admin.manage_assignments'
ON CONFLICT DO NOTHING;
