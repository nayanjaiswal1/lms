-- Rebuilds batches / cohort_groups / batch_members from the group tree. The old
-- model had two kinds of node; the tree does not remember which was which, so a
-- group with children becomes a cohort group and every other group a batch.
-- Rows that referenced a group that becomes a cohort group (members, courses,
-- chat, sessions, projects) cannot exist in the old shape, so the rollback
-- refuses to run while any do. The dead enroll_batch_members_in_course trigger
-- function and the hidden "Project Workspaces" batch are not rebuilt.

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM project_assignments WHERE group_id IS NULL) THEN
        RAISE EXCEPTION 'groups rollback: project_assignments without a group cannot be represented; delete or reassign them first';
    END IF;
    IF EXISTS (
        SELECT 1 FROM groups p
        WHERE EXISTS (SELECT 1 FROM groups c WHERE c.parent_id = p.id)
          AND (EXISTS (SELECT 1 FROM group_members m WHERE m.group_id = p.id)
            OR EXISTS (SELECT 1 FROM project_assignments a WHERE a.group_id = p.id)
            OR EXISTS (SELECT 1 FROM group_messages g WHERE g.group_id = p.id)
            OR EXISTS (SELECT 1 FROM mentor_sessions s WHERE s.group_id = p.id)
            OR EXISTS (SELECT 1 FROM calendar_events e WHERE e.group_id = p.id)
            OR EXISTS (SELECT 1 FROM group_invitations i WHERE i.group_id = p.id)
            OR EXISTS (SELECT 1 FROM group_member_details d WHERE d.group_id = p.id))
    ) THEN
        RAISE EXCEPTION 'groups rollback: a group with children has members or module data; move it to a leaf group first';
    END IF;
END $$;

CREATE TEMP TABLE _parent_groups ON COMMIT DROP AS
SELECT id FROM groups p WHERE EXISTS (SELECT 1 FROM groups c WHERE c.parent_id = p.id);

CREATE TABLE cohort_groups (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    parent_id uuid,
    name text NOT NULL,
    slug text NOT NULL,
    level_label text,
    status text DEFAULT 'active'::text NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT cohort_groups_no_self_parent CHECK (((parent_id IS NULL) OR (parent_id <> id))),
    CONSTRAINT cohort_groups_status_check CHECK ((status = ANY (ARRAY['active'::text, 'archived'::text]))),
    CONSTRAINT cohort_groups_pkey PRIMARY KEY (id),
    CONSTRAINT cohort_groups_org_fk FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT cohort_groups_parent_fk FOREIGN KEY (parent_id) REFERENCES cohort_groups(id) ON DELETE CASCADE
);
CREATE INDEX idx_cohort_groups_org ON cohort_groups USING btree (org_id, status);
CREATE INDEX idx_cohort_groups_parent ON cohort_groups USING btree (parent_id);
CREATE UNIQUE INDEX idx_cohort_groups_slug ON cohort_groups USING btree (org_id, slug);

CREATE TABLE batches (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    name text NOT NULL,
    slug text NOT NULL,
    description text,
    status text DEFAULT 'active'::text NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    starts_at timestamp with time zone,
    ends_at timestamp with time zone,
    image_url text,
    cohort_group_id uuid,
    mentor_id uuid,
    CONSTRAINT batches_schedule_chk CHECK (((starts_at IS NULL) OR (ends_at IS NULL) OR (ends_at > starts_at))),
    CONSTRAINT batches_status_check CHECK ((status = ANY (ARRAY['active'::text, 'archived'::text]))),
    CONSTRAINT batches_pkey PRIMARY KEY (id),
    CONSTRAINT batches_org_id_slug_key UNIQUE (org_id, slug),
    CONSTRAINT batches_cohort_group_id_fkey FOREIGN KEY (cohort_group_id) REFERENCES cohort_groups(id) ON DELETE SET NULL,
    CONSTRAINT batches_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT batches_mentor_id_fkey FOREIGN KEY (mentor_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT batches_org_id_fkey FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE
);
CREATE INDEX idx_batches_cohort_group ON batches USING btree (cohort_group_id);
CREATE INDEX idx_batches_org ON batches USING btree (org_id, status);
CREATE INDEX idx_batches_schedule ON batches USING btree (starts_at, ends_at) WHERE (starts_at IS NOT NULL);

CREATE TABLE batch_members (
    batch_id uuid NOT NULL,
    user_id uuid NOT NULL,
    added_at timestamp with time zone DEFAULT now() NOT NULL,
    role text DEFAULT 'student'::text NOT NULL,
    added_by uuid,
    CONSTRAINT batch_members_pkey PRIMARY KEY (batch_id, user_id),
    CONSTRAINT batch_members_batch_id_fkey FOREIGN KEY (batch_id) REFERENCES batches(id) ON DELETE CASCADE,
    CONSTRAINT batch_members_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX idx_batch_members_user ON batch_members USING btree (user_id);

-- Parents first, then children, so the self-referencing FK always resolves.
INSERT INTO cohort_groups (id, org_id, parent_id, name, slug, level_label, status, created_by, created_at, updated_at)
SELECT id, org_id, NULL, name, slug, level_label, status, created_by, created_at, updated_at
FROM groups WHERE id IN (SELECT id FROM _parent_groups);
UPDATE cohort_groups cg SET parent_id = g.parent_id
FROM groups g WHERE g.id = cg.id AND g.parent_id IS NOT NULL;

INSERT INTO batches (id, org_id, name, slug, description, status, created_by, created_at, updated_at,
                     starts_at, ends_at, image_url, cohort_group_id, mentor_id)
SELECT g.id, g.org_id, g.name, g.slug, g.description, g.status, g.created_by, g.created_at, g.updated_at,
       g.starts_at, g.ends_at, g.image_url, g.parent_id,
       (SELECT m.user_id FROM group_members m WHERE m.group_id = g.id AND m.is_lead)
FROM groups g WHERE g.id NOT IN (SELECT id FROM _parent_groups);

INSERT INTO batch_members (batch_id, user_id, added_at, role, added_by)
SELECT group_id, user_id, added_at, role, added_by FROM group_members
WHERE group_id NOT IN (SELECT id FROM _parent_groups);

-- ─── Feature tables back to batch_id ─────────────────────────────────────────

ALTER TABLE enrollments DROP CONSTRAINT enrollments_group_id_fkey;
UPDATE enrollments SET group_id = NULL WHERE group_id IN (SELECT id FROM _parent_groups);
ALTER TABLE enrollments RENAME COLUMN group_id TO batch_id;
ALTER INDEX idx_enrollments_group RENAME TO idx_enrollments_batch;
ALTER TABLE enrollments ADD CONSTRAINT enrollments_batch_id_fkey
    FOREIGN KEY (batch_id) REFERENCES batches(id) ON DELETE SET NULL;

ALTER TABLE xp_events DROP CONSTRAINT xp_events_group_id_fkey;
UPDATE xp_events SET group_id = NULL WHERE group_id IN (SELECT id FROM _parent_groups);
ALTER TABLE xp_events RENAME COLUMN group_id TO batch_id;
ALTER INDEX idx_xp_events_group RENAME TO idx_xp_events_batch;
ALTER TABLE xp_events ADD CONSTRAINT xp_events_batch_id_fkey
    FOREIGN KEY (batch_id) REFERENCES batches(id) ON DELETE SET NULL;

ALTER TABLE calendar_events DROP CONSTRAINT calendar_events_group_fk;
ALTER TABLE calendar_events RENAME COLUMN group_id TO batch_id;
ALTER INDEX idx_calendar_events_group RENAME TO idx_calendar_events_batch;
ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_batch_id_fkey
    FOREIGN KEY (batch_id) REFERENCES batches(id) ON DELETE CASCADE;

ALTER TABLE mentor_sessions DROP CONSTRAINT mentor_sessions_group_fk;
ALTER TABLE mentor_sessions DROP CONSTRAINT mentor_sessions_subject_chk;
ALTER TABLE mentor_sessions RENAME COLUMN group_id TO batch_id;
ALTER INDEX mentor_sessions_group_idx RENAME TO mentor_sessions_batch_idx;
ALTER TABLE mentor_sessions ADD CONSTRAINT mentor_sessions_subject_chk CHECK (
    ((student_id IS NOT NULL) AND (batch_id IS NULL)) OR ((student_id IS NULL) AND (batch_id IS NOT NULL)));
ALTER TABLE mentor_sessions ADD CONSTRAINT mentor_sessions_batch_id_fkey
    FOREIGN KEY (batch_id) REFERENCES batches(id) ON DELETE CASCADE;

ALTER TABLE group_messages DROP CONSTRAINT group_messages_group_id_fkey;
ALTER TABLE group_messages RENAME TO batch_messages;
ALTER TABLE batch_messages RENAME COLUMN group_id TO batch_id;
ALTER TABLE batch_messages RENAME CONSTRAINT group_messages_body_check TO batch_messages_body_check;
ALTER TABLE batch_messages RENAME CONSTRAINT group_messages_type_check TO batch_messages_type_check;
ALTER TABLE batch_messages RENAME CONSTRAINT group_messages_pkey TO batch_messages_pkey;
ALTER TABLE batch_messages RENAME CONSTRAINT group_messages_parent_id_fkey TO batch_messages_parent_id_fkey;
ALTER TABLE batch_messages RENAME CONSTRAINT group_messages_sender_id_fkey TO batch_messages_sender_id_fkey;
ALTER INDEX idx_group_messages_group_ts RENAME TO idx_batch_messages_batch_ts;
ALTER INDEX idx_group_messages_parent RENAME TO idx_batch_messages_parent;
ALTER INDEX idx_group_messages_pinned RENAME TO idx_batch_messages_pinned;
ALTER INDEX idx_group_messages_sender RENAME TO idx_batch_messages_sender;
ALTER INDEX idx_group_messages_unresolved RENAME TO idx_batch_messages_unresolved;
ALTER TABLE batch_messages ADD CONSTRAINT batch_messages_batch_id_fkey
    FOREIGN KEY (batch_id) REFERENCES batches(id) ON DELETE CASCADE;

ALTER TABLE group_invitations DROP CONSTRAINT group_invitations_group_fk;
ALTER TABLE group_invitations RENAME TO batch_invitations;
ALTER TABLE batch_invitations RENAME COLUMN group_id TO batch_id;
ALTER TABLE batch_invitations RENAME CONSTRAINT group_invitations_pkey TO batch_invitations_pkey;
ALTER TABLE batch_invitations RENAME CONSTRAINT group_invitations_group_id_email_key TO batch_invitations_batch_id_email_key;
ALTER TABLE batch_invitations RENAME CONSTRAINT group_invitations_token_hash_key TO batch_invitations_token_hash_key;
ALTER TABLE batch_invitations RENAME CONSTRAINT group_invitations_import_job_id_fkey TO batch_invitations_import_job_id_fkey;
ALTER TABLE batch_invitations RENAME CONSTRAINT group_invitations_invited_by_fkey TO batch_invitations_invited_by_fkey;
ALTER TABLE batch_invitations RENAME CONSTRAINT group_invitations_org_id_fkey TO batch_invitations_org_id_fkey;
ALTER INDEX idx_group_invitations_group RENAME TO idx_batch_invitations_batch;
ALTER INDEX idx_group_invitations_email RENAME TO idx_batch_invitations_email;
ALTER INDEX idx_group_invitations_expires RENAME TO idx_batch_invitations_expires;
ALTER INDEX idx_group_invitations_import_job_id RENAME TO idx_batch_invitations_import_job_id;
ALTER INDEX idx_group_invitations_org RENAME TO idx_batch_invitations_org;
ALTER TABLE batch_invitations ADD CONSTRAINT batch_invitations_batch_id_fkey
    FOREIGN KEY (batch_id) REFERENCES batches(id) ON DELETE CASCADE;

ALTER TABLE group_member_details DROP CONSTRAINT group_member_details_group_id_fkey;
ALTER TABLE group_member_details RENAME TO batch_member_details;
ALTER TABLE batch_member_details RENAME COLUMN group_id TO batch_id;
ALTER TABLE batch_member_details RENAME CONSTRAINT group_member_details_status_check TO batch_member_details_status_check;
ALTER TABLE batch_member_details RENAME CONSTRAINT group_member_details_pkey TO batch_member_details_pkey;
ALTER TABLE batch_member_details RENAME CONSTRAINT group_member_details_user_id_fkey TO batch_member_details_user_id_fkey;
ALTER INDEX idx_gmd_roll RENAME TO idx_bmd_roll;
ALTER INDEX idx_gmd_user RENAME TO idx_bmd_user;
ALTER TABLE batch_member_details ADD CONSTRAINT batch_member_details_batch_id_fkey
    FOREIGN KEY (batch_id) REFERENCES batches(id) ON DELETE CASCADE;

ALTER TABLE project_assignments DROP CONSTRAINT project_assignments_group_fk;
DROP INDEX uq_project_assignments_group_slug;
DROP INDEX uq_project_assignments_org_slug_ungrouped;
DROP INDEX idx_project_assignments_group_status;
ALTER TABLE project_assignments RENAME COLUMN group_id TO batch_id;
ALTER TABLE project_assignments ALTER COLUMN batch_id SET NOT NULL;
ALTER TABLE project_assignments ADD CONSTRAINT project_assignments_batch_slug_key UNIQUE (batch_id, slug);
ALTER TABLE project_assignments ADD CONSTRAINT project_assignments_batch_fk
    FOREIGN KEY (batch_id) REFERENCES batches(id) ON DELETE CASCADE;
CREATE INDEX idx_project_assignments_batch_status ON project_assignments USING btree (batch_id, status);

ALTER TABLE workspace_projects DROP CONSTRAINT workspace_projects_assignment_id_fkey;
DROP INDEX workspace_projects_assignment_idx;
ALTER TABLE workspace_projects RENAME COLUMN assignment_id TO cohort_id;
ALTER TABLE workspace_projects ADD CONSTRAINT workspace_projects_cohort_id_fkey
    FOREIGN KEY (cohort_id) REFERENCES project_assignments(id) ON DELETE SET NULL;
CREATE INDEX workspace_projects_cohort_idx ON workspace_projects USING btree (cohort_id)
    WHERE cohort_id IS NOT NULL;

-- ─── Polymorphic references ──────────────────────────────────────────────────

DROP INDEX uq_content_assignments_target;
ALTER TABLE content_assignments DROP CONSTRAINT content_assignments_assignee_type_check;
UPDATE content_assignments ca SET assignee_type = CASE
    WHEN ca.assignee_id IN (SELECT id FROM _parent_groups) THEN 'cohort_group' ELSE 'batch' END
WHERE ca.assignee_type = 'group';
ALTER TABLE content_assignments ADD CONSTRAINT content_assignments_assignee_type_check
    CHECK (assignee_type IN ('user', 'batch', 'cohort_group', 'org'));

ALTER TABLE assessments DROP CONSTRAINT assessments_parent_type_check;
UPDATE assessments SET parent_type = 'batch' WHERE parent_type = 'group';
ALTER TABLE assessments ADD CONSTRAINT assessments_parent_type_check
    CHECK (parent_type IN ('standalone', 'course', 'module', 'roadmap', 'batch', 'bootcamp', 'hiring'));

ALTER TABLE content_reactions DROP CONSTRAINT content_reactions_target_type_check;
UPDATE content_reactions SET target_type = 'batch_message' WHERE target_type = 'group_message';
ALTER TABLE content_reactions ADD CONSTRAINT content_reactions_target_type_check
    CHECK (target_type IN ('batch_message', 'interview_exp_qna'));

DELETE FROM role_permissions WHERE permission_id = (SELECT id FROM permissions WHERE code = 'groups.manage');
DELETE FROM permissions WHERE code = 'groups.manage';

DROP TABLE group_members;
DROP TABLE groups;
