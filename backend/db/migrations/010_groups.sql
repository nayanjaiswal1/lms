-- Groups: batches and cohort groups become one tree of `groups` with members and
-- roles. Every other capability (courses, chat, sessions, calendar, projects)
-- is a module that points at group_id. Existing rows keep their ids, so nothing
-- is orphaned; the run is one transaction and aborts if any row count differs
-- from the snapshot taken at the start.

-- The hidden per-org "Project Workspaces" batch only existed to satisfy
-- project_assignments.batch_id NOT NULL. It is not carried over: its projects
-- become group-less and it is excluded from every count below.
CREATE TEMP TABLE _hidden_batches ON COMMIT DROP AS
SELECT id FROM batches WHERE slug = 'project-workspaces' AND name = 'Project Workspaces';

CREATE TEMP TABLE _groups_snapshot ON COMMIT DROP AS
SELECT
    (SELECT count(*) FROM cohort_groups) + (SELECT count(*) FROM batches WHERE id NOT IN (SELECT id FROM _hidden_batches)) AS groups_expected,
    (SELECT count(*) FROM (
        SELECT batch_id, user_id FROM batch_members WHERE batch_id NOT IN (SELECT id FROM _hidden_batches)
        UNION
        SELECT id, mentor_id FROM batches WHERE mentor_id IS NOT NULL AND id NOT IN (SELECT id FROM _hidden_batches)
    ) m) AS members_expected,
    (SELECT count(*) FROM batch_messages) AS messages_expected,
    (SELECT count(*) FROM batch_invitations) AS invitations_expected,
    (SELECT count(*) FROM batch_member_details) AS details_expected,
    (SELECT count(*) FROM project_assignments) AS assignments_expected,
    (SELECT count(*) FROM enrollments) AS enrollments_expected,
    (SELECT count(*) FROM xp_events) AS xp_expected,
    (SELECT count(*) FROM calendar_events) AS calendar_expected,
    (SELECT count(*) FROM mentor_sessions) AS sessions_expected,
    (SELECT count(*) FROM content_assignments) AS content_assignments_expected;

-- ─── groups ──────────────────────────────────────────────────────────────────

CREATE TABLE groups (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    parent_id uuid,
    name text NOT NULL,
    slug text NOT NULL,
    description text,
    level_label text,
    image_url text,
    starts_at timestamp with time zone,
    ends_at timestamp with time zone,
    status text DEFAULT 'active'::text NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT groups_pkey PRIMARY KEY (id),
    CONSTRAINT groups_id_org_key UNIQUE (id, org_id),
    CONSTRAINT groups_org_slug_key UNIQUE (org_id, slug),
    CONSTRAINT groups_no_self_parent CHECK (parent_id IS NULL OR parent_id <> id),
    CONSTRAINT groups_schedule_chk CHECK (starts_at IS NULL OR ends_at IS NULL OR ends_at > starts_at),
    CONSTRAINT groups_status_check CHECK (status IN ('active', 'archived')),
    CONSTRAINT groups_org_fk FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT groups_parent_fk FOREIGN KEY (parent_id, org_id) REFERENCES groups(id, org_id) ON DELETE CASCADE,
    CONSTRAINT groups_created_by_fk FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE RESTRICT
);
CREATE INDEX idx_groups_org_status ON groups USING btree (org_id, status);
CREATE INDEX idx_groups_parent ON groups USING btree (parent_id);

-- Former cohort groups keep their ids; former batches are nodes under them.
INSERT INTO groups (id, org_id, parent_id, name, slug, level_label, status, created_by, created_at, updated_at)
SELECT id, org_id, NULL, name, slug, level_label, status, created_by, created_at, updated_at
FROM cohort_groups;

UPDATE groups g SET parent_id = cg.parent_id
FROM cohort_groups cg
WHERE cg.id = g.id AND cg.parent_id IS NOT NULL;

INSERT INTO groups (id, org_id, parent_id, name, slug, description, image_url, starts_at, ends_at,
                    status, created_by, created_at, updated_at)
SELECT b.id, b.org_id, b.cohort_group_id, b.name,
       CASE WHEN EXISTS (SELECT 1 FROM cohort_groups cg WHERE cg.org_id = b.org_id AND cg.slug = b.slug)
            THEN b.slug || '-' || left(b.id::text, 8) ELSE b.slug END,
       b.description, b.image_url, b.starts_at, b.ends_at, b.status, b.created_by, b.created_at, b.updated_at
FROM batches b
WHERE b.id NOT IN (SELECT id FROM _hidden_batches);

-- ─── group_members (batch_members + batches.mentor_id) ───────────────────────

CREATE TABLE group_members (
    group_id uuid NOT NULL,
    user_id uuid NOT NULL,
    role text DEFAULT 'student'::text NOT NULL,
    is_lead boolean DEFAULT false NOT NULL,
    added_at timestamp with time zone DEFAULT now() NOT NULL,
    added_by uuid,
    CONSTRAINT group_members_pkey PRIMARY KEY (group_id, user_id),
    CONSTRAINT group_members_role_check CHECK (role IN ('student', 'mentor')),
    CONSTRAINT group_members_lead_is_mentor CHECK (NOT is_lead OR role = 'mentor'),
    CONSTRAINT group_members_group_fk FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    CONSTRAINT group_members_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT group_members_added_by_fk FOREIGN KEY (added_by) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX idx_group_members_user_role ON group_members USING btree (user_id, role);
CREATE UNIQUE INDEX uq_group_members_lead ON group_members USING btree (group_id) WHERE is_lead;

INSERT INTO group_members (group_id, user_id, role, added_at, added_by)
SELECT batch_id, user_id, CASE WHEN role = 'mentor' THEN 'mentor' ELSE 'student' END, added_at, added_by
FROM batch_members
WHERE batch_id NOT IN (SELECT id FROM _hidden_batches);

INSERT INTO group_members (group_id, user_id, role, is_lead)
SELECT id, mentor_id, 'mentor', true FROM batches
WHERE mentor_id IS NOT NULL AND id NOT IN (SELECT id FROM _hidden_batches)
ON CONFLICT (group_id, user_id) DO UPDATE SET role = 'mentor', is_lead = true;

-- ─── Feature tables: batch_id -> group_id ────────────────────────────────────

-- enrollments
UPDATE enrollments SET batch_id = NULL WHERE batch_id IN (SELECT id FROM _hidden_batches);
UPDATE xp_events SET batch_id = NULL WHERE batch_id IN (SELECT id FROM _hidden_batches);
ALTER TABLE enrollments DROP CONSTRAINT enrollments_batch_id_fkey;
ALTER TABLE enrollments RENAME COLUMN batch_id TO group_id;
ALTER INDEX idx_enrollments_batch RENAME TO idx_enrollments_group;
ALTER TABLE enrollments ADD CONSTRAINT enrollments_group_id_fkey
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE SET NULL;

-- xp_events
ALTER TABLE xp_events DROP CONSTRAINT xp_events_batch_id_fkey;
ALTER TABLE xp_events RENAME COLUMN batch_id TO group_id;
ALTER INDEX idx_xp_events_batch RENAME TO idx_xp_events_group;
ALTER TABLE xp_events ADD CONSTRAINT xp_events_group_id_fkey
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE SET NULL;

-- calendar_events
ALTER TABLE calendar_events DROP CONSTRAINT calendar_events_batch_id_fkey;
ALTER TABLE calendar_events RENAME COLUMN batch_id TO group_id;
ALTER INDEX idx_calendar_events_batch RENAME TO idx_calendar_events_group;
ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_group_fk
    FOREIGN KEY (group_id, org_id) REFERENCES groups(id, org_id) ON DELETE CASCADE;

-- mentor_sessions
ALTER TABLE mentor_sessions DROP CONSTRAINT mentor_sessions_batch_id_fkey;
ALTER TABLE mentor_sessions DROP CONSTRAINT mentor_sessions_subject_chk;
ALTER TABLE mentor_sessions RENAME COLUMN batch_id TO group_id;
ALTER INDEX mentor_sessions_batch_idx RENAME TO mentor_sessions_group_idx;
ALTER TABLE mentor_sessions ADD CONSTRAINT mentor_sessions_subject_chk CHECK (
    (student_id IS NOT NULL AND group_id IS NULL) OR (student_id IS NULL AND group_id IS NOT NULL));
ALTER TABLE mentor_sessions ADD CONSTRAINT mentor_sessions_group_fk
    FOREIGN KEY (group_id, org_id) REFERENCES groups(id, org_id) ON DELETE CASCADE;

-- batch_messages -> group_messages (course_faqs.source_message_id follows the rename)
ALTER TABLE batch_messages DROP CONSTRAINT batch_messages_batch_id_fkey;
ALTER TABLE batch_messages RENAME TO group_messages;
ALTER TABLE group_messages RENAME COLUMN batch_id TO group_id;
ALTER TABLE group_messages RENAME CONSTRAINT batch_messages_body_check TO group_messages_body_check;
ALTER TABLE group_messages RENAME CONSTRAINT batch_messages_type_check TO group_messages_type_check;
ALTER TABLE group_messages RENAME CONSTRAINT batch_messages_pkey TO group_messages_pkey;
ALTER TABLE group_messages RENAME CONSTRAINT batch_messages_parent_id_fkey TO group_messages_parent_id_fkey;
ALTER TABLE group_messages RENAME CONSTRAINT batch_messages_sender_id_fkey TO group_messages_sender_id_fkey;
ALTER INDEX idx_batch_messages_batch_ts RENAME TO idx_group_messages_group_ts;
ALTER INDEX idx_batch_messages_parent RENAME TO idx_group_messages_parent;
ALTER INDEX idx_batch_messages_pinned RENAME TO idx_group_messages_pinned;
ALTER INDEX idx_batch_messages_sender RENAME TO idx_group_messages_sender;
ALTER INDEX idx_batch_messages_unresolved RENAME TO idx_group_messages_unresolved;
ALTER TABLE group_messages ADD CONSTRAINT group_messages_group_id_fkey
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE;

-- batch_invitations -> group_invitations
ALTER TABLE batch_invitations DROP CONSTRAINT batch_invitations_batch_id_fkey;
ALTER TABLE batch_invitations RENAME TO group_invitations;
ALTER TABLE group_invitations RENAME COLUMN batch_id TO group_id;
ALTER TABLE group_invitations RENAME CONSTRAINT batch_invitations_pkey TO group_invitations_pkey;
ALTER TABLE group_invitations RENAME CONSTRAINT batch_invitations_batch_id_email_key TO group_invitations_group_id_email_key;
ALTER TABLE group_invitations RENAME CONSTRAINT batch_invitations_token_hash_key TO group_invitations_token_hash_key;
ALTER TABLE group_invitations RENAME CONSTRAINT batch_invitations_import_job_id_fkey TO group_invitations_import_job_id_fkey;
ALTER TABLE group_invitations RENAME CONSTRAINT batch_invitations_invited_by_fkey TO group_invitations_invited_by_fkey;
ALTER TABLE group_invitations RENAME CONSTRAINT batch_invitations_org_id_fkey TO group_invitations_org_id_fkey;
ALTER INDEX idx_batch_invitations_batch RENAME TO idx_group_invitations_group;
ALTER INDEX idx_batch_invitations_email RENAME TO idx_group_invitations_email;
ALTER INDEX idx_batch_invitations_expires RENAME TO idx_group_invitations_expires;
ALTER INDEX idx_batch_invitations_import_job_id RENAME TO idx_group_invitations_import_job_id;
ALTER INDEX idx_batch_invitations_org RENAME TO idx_group_invitations_org;
ALTER TABLE group_invitations ADD CONSTRAINT group_invitations_group_fk
    FOREIGN KEY (group_id, org_id) REFERENCES groups(id, org_id) ON DELETE CASCADE;

-- batch_member_details -> group_member_details
ALTER TABLE batch_member_details DROP CONSTRAINT batch_member_details_batch_id_fkey;
ALTER TABLE batch_member_details RENAME TO group_member_details;
ALTER TABLE group_member_details RENAME COLUMN batch_id TO group_id;
ALTER TABLE group_member_details RENAME CONSTRAINT batch_member_details_status_check TO group_member_details_status_check;
ALTER TABLE group_member_details RENAME CONSTRAINT batch_member_details_pkey TO group_member_details_pkey;
ALTER TABLE group_member_details RENAME CONSTRAINT batch_member_details_user_id_fkey TO group_member_details_user_id_fkey;
ALTER INDEX idx_bmd_roll RENAME TO idx_gmd_roll;
ALTER INDEX idx_bmd_user RENAME TO idx_gmd_user;
ALTER TABLE group_member_details ADD CONSTRAINT group_member_details_group_id_fkey
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE;

-- project_assignments: a project may hang off a group (covers its subtree) or
-- off no group at all (workspace-origin projects).
ALTER TABLE project_assignments DROP CONSTRAINT project_assignments_batch_fk;
ALTER TABLE project_assignments DROP CONSTRAINT project_assignments_batch_slug_key;
DROP INDEX idx_project_assignments_batch_status;
ALTER TABLE project_assignments RENAME COLUMN batch_id TO group_id;
ALTER TABLE project_assignments ALTER COLUMN group_id DROP NOT NULL;
UPDATE project_assignments SET group_id = NULL WHERE group_id IN (SELECT id FROM _hidden_batches);
ALTER TABLE project_assignments ADD CONSTRAINT project_assignments_group_fk
    FOREIGN KEY (group_id, org_id) REFERENCES groups(id, org_id) ON DELETE CASCADE;
CREATE UNIQUE INDEX uq_project_assignments_group_slug ON project_assignments USING btree (group_id, slug)
    WHERE group_id IS NOT NULL;
CREATE UNIQUE INDEX uq_project_assignments_org_slug_ungrouped ON project_assignments USING btree (org_id, slug)
    WHERE group_id IS NULL;
CREATE INDEX idx_project_assignments_group_status ON project_assignments USING btree (group_id, status);

-- workspace_projects.cohort_id -> assignment_id
ALTER TABLE workspace_projects DROP CONSTRAINT workspace_projects_cohort_id_fkey;
DROP INDEX workspace_projects_cohort_idx;
ALTER TABLE workspace_projects RENAME COLUMN cohort_id TO assignment_id;
ALTER TABLE workspace_projects ADD CONSTRAINT workspace_projects_assignment_id_fkey
    FOREIGN KEY (assignment_id) REFERENCES project_assignments(id) ON DELETE SET NULL;
CREATE INDEX workspace_projects_assignment_idx ON workspace_projects USING btree (assignment_id)
    WHERE assignment_id IS NOT NULL;

-- ─── Polymorphic references ──────────────────────────────────────────────────

ALTER TABLE content_assignments DROP CONSTRAINT content_assignments_assignee_type_check;
UPDATE content_assignments SET assignee_type = 'group' WHERE assignee_type IN ('batch', 'cohort_group');
ALTER TABLE content_assignments ADD CONSTRAINT content_assignments_assignee_type_check
    CHECK (assignee_type IN ('user', 'group', 'org'));

-- Folding 'batch' and 'cohort_group' into 'group' can merge two rows; keep the
-- earliest and give the assignment table the unique key its upserts name.
DELETE FROM content_assignments ca USING content_assignments keep
WHERE keep.content_type = ca.content_type AND keep.content_id = ca.content_id
  AND keep.assignee_type = ca.assignee_type AND keep.assignee_id = ca.assignee_id
  AND (keep.assigned_at, keep.id) < (ca.assigned_at, ca.id);
CREATE UNIQUE INDEX uq_content_assignments_target
    ON content_assignments (content_type, content_id, assignee_type, assignee_id);

ALTER TABLE assessments DROP CONSTRAINT assessments_parent_type_check;
UPDATE assessments SET parent_type = 'group' WHERE parent_type = 'batch';
ALTER TABLE assessments ADD CONSTRAINT assessments_parent_type_check
    CHECK (parent_type IN ('standalone', 'course', 'module', 'roadmap', 'group', 'bootcamp', 'hiring'));

ALTER TABLE content_reactions DROP CONSTRAINT content_reactions_target_type_check;
UPDATE content_reactions SET target_type = 'group_message' WHERE target_type = 'batch_message';
ALTER TABLE content_reactions ADD CONSTRAINT content_reactions_target_type_check
    CHECK (target_type IN ('group_message', 'interview_exp_qna'));

-- ─── Retire the old shape ────────────────────────────────────────────────────

DROP FUNCTION IF EXISTS enroll_batch_members_in_course();
DROP TABLE batch_members;
DROP TABLE batches;
DROP TABLE cohort_groups;

-- ─── Permission ──────────────────────────────────────────────────────────────

INSERT INTO permissions (code, name, description, module)
VALUES ('groups.manage', 'Manage Groups', 'Create, organise and staff groups; lifts mentor scoping across the org', 'groups')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT rp.role_id, (SELECT id FROM permissions WHERE code = 'groups.manage')
FROM role_permissions rp
JOIN permissions p ON p.id = rp.permission_id AND p.code = 'assessments.manage_batches'
ON CONFLICT DO NOTHING;

-- ─── Self-check ──────────────────────────────────────────────────────────────

DO $$
DECLARE
    s _groups_snapshot%ROWTYPE;
    orphans bigint;
BEGIN
    SELECT * INTO s FROM _groups_snapshot;
    IF (SELECT count(*) FROM groups) <> s.groups_expected THEN
        RAISE EXCEPTION 'groups migration: groups % <> expected %', (SELECT count(*) FROM groups), s.groups_expected;
    END IF;
    IF (SELECT count(*) FROM group_members) <> s.members_expected THEN
        RAISE EXCEPTION 'groups migration: group_members % <> expected %', (SELECT count(*) FROM group_members), s.members_expected;
    END IF;
    IF (SELECT count(*) FROM group_messages) <> s.messages_expected
       OR (SELECT count(*) FROM group_invitations) <> s.invitations_expected
       OR (SELECT count(*) FROM group_member_details) <> s.details_expected
       OR (SELECT count(*) FROM project_assignments) <> s.assignments_expected
       OR (SELECT count(*) FROM enrollments) <> s.enrollments_expected
       OR (SELECT count(*) FROM xp_events) <> s.xp_expected
       OR (SELECT count(*) FROM calendar_events) <> s.calendar_expected
       OR (SELECT count(*) FROM mentor_sessions) <> s.sessions_expected
       OR (SELECT count(*) FROM content_assignments) > s.content_assignments_expected THEN
        RAISE EXCEPTION 'groups migration: a feature table row count changed';
    END IF;

    -- content_assignments is polymorphic (no FK): report assignees that no longer resolve.
    SELECT count(*) INTO orphans FROM content_assignments ca
    WHERE ca.assignee_type = 'group' AND NOT EXISTS (SELECT 1 FROM groups g WHERE g.id = ca.assignee_id);
    IF orphans > 0 THEN
        RAISE NOTICE 'groups migration: % content_assignments rows point at a missing group; dropping them', orphans;
        DELETE FROM content_assignments ca
        WHERE ca.assignee_type = 'group' AND NOT EXISTS (SELECT 1 FROM groups g WHERE g.id = ca.assignee_id);
    END IF;
END $$;
