-- 023_merge_roadmaps_into_paths.sql
-- "Sheets" become "paths", and a roadmap becomes a path with kind = 'roadmap' (plain ones are kind = 'list'):
-- one data model, one API, one progress machinery.
-- Phases and milestones are the two grouping levels (path_items.group_path); modules are path_items whose
-- topic_tag is 'rm:<item id>', so completion, notes, stars and spaced revision ride on user_problem_progress.
-- Greenfield: roadmaps / roadmap_module_progress rows are not carried over (fixtures re-create them).

-- ── Rename sheets -> paths (tables, columns, constraints, indexes, permission code) ──────────────────────────
ALTER TABLE sheets RENAME TO paths;
ALTER TABLE sheet_items RENAME TO path_items;
ALTER TABLE user_sheets RENAME TO user_paths;
ALTER TABLE user_sheet_preferences RENAME TO user_path_preferences;
ALTER TABLE path_items RENAME COLUMN sheet_id TO path_id;
ALTER TABLE user_paths RENAME COLUMN sheet_id TO path_id;
ALTER TABLE paths RENAME COLUMN source_sheet_ids TO source_path_ids;

DO $$
DECLARE r record;
BEGIN
    FOR r IN SELECT conrelid::regclass::text AS tbl, conname FROM pg_constraint
              WHERE conrelid IN ('paths'::regclass, 'path_items'::regclass, 'user_paths'::regclass, 'user_path_preferences'::regclass)
                AND conname LIKE '%sheet%' LOOP
        EXECUTE format('ALTER TABLE %s RENAME CONSTRAINT %I TO %I', r.tbl, r.conname, replace(r.conname, 'sheet', 'path'));
    END LOOP;
    FOR r IN SELECT i.indexname FROM pg_indexes i
              WHERE i.schemaname = current_schema()
                AND i.tablename IN ('paths', 'path_items', 'user_paths', 'user_path_preferences')
                AND i.indexname LIKE '%sheet%' LOOP
        EXECUTE format('ALTER INDEX %I RENAME TO %I', r.indexname, replace(r.indexname, 'sheet', 'path'));
    END LOOP;
END $$;

UPDATE permissions SET code = 'content.paths', name = 'Learning Paths',
       description = 'Access learning paths: problem lists and AI roadmaps'
 WHERE code = 'content.sheets';

ALTER TABLE paths
    ADD COLUMN kind             text    NOT NULL DEFAULT 'list',
    ADD COLUMN org_id           uuid    REFERENCES organizations (id) ON DELETE SET NULL,
    ADD COLUMN is_public        boolean NOT NULL DEFAULT false,
    ADD COLUMN mode             text,
    ADD COLUMN status           text,
    ADD COLUMN goal_description text,
    ADD COLUMN target_role      text,
    ADD COLUMN skill_level      text,
    ADD COLUMN timeframe_weeks  integer,
    ADD COLUMN focus_areas      jsonb   NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN generation_error text,
    ADD COLUMN generated_at     timestamptz,
    ADD COLUMN deleted_at       timestamptz,
    -- metadata of the two grouping levels, keyed by group path joined with '/':
    -- {"Phase": {description, estimated_weeks}, "Phase/Milestone": {description, estimated_hours}}
    ADD COLUMN group_meta       jsonb   NOT NULL DEFAULT '{}'::jsonb,
    ADD CONSTRAINT paths_kind_check CHECK (kind IN ('list', 'roadmap')),
    ADD CONSTRAINT paths_mode_check CHECK (mode IN ('generated', 'defined')),
    ADD CONSTRAINT paths_status_check CHECK (status IN ('generating', 'active', 'completed', 'archived', 'failed')),
    ADD CONSTRAINT paths_timeframe_weeks_check CHECK (timeframe_weeks BETWEEN 1 AND 104),
    ADD CONSTRAINT paths_goal_description_check CHECK (length(goal_description) BETWEEN 1 AND 2000),
    ADD CONSTRAINT paths_kind_columns_check CHECK (
        (kind = 'list' AND mode IS NULL AND status IS NULL AND goal_description IS NULL AND target_role IS NULL
            AND skill_level IS NULL AND timeframe_weeks IS NULL AND generation_error IS NULL
            AND generated_at IS NULL AND deleted_at IS NULL)
        OR (kind = 'roadmap' AND mode IS NOT NULL AND status IS NOT NULL AND goal_description IS NOT NULL)
    );

CREATE INDEX paths_roadmap_owner_idx ON paths (created_by, status) WHERE kind = 'roadmap' AND deleted_at IS NULL;
CREATE INDEX paths_roadmap_public_idx ON paths (created_at DESC) WHERE kind = 'roadmap' AND is_public AND deleted_at IS NULL;

ALTER TABLE path_items
    ADD COLUMN group_path        text[]  NOT NULL DEFAULT '{}',
    ADD COLUMN description       text,
    ADD COLUMN item_type         text,
    ADD COLUMN resource_type     text,
    ADD COLUMN resource_id       uuid,
    ADD COLUMN estimated_minutes integer,
    ADD CONSTRAINT path_items_item_type_check CHECK (item_type IN ('course', 'lab', 'dsa_problem', 'project', 'reading', 'quiz')),
    ADD CONSTRAINT path_items_resource_type_check CHECK (resource_type IN ('course', 'lab', 'question')),
    ADD CONSTRAINT path_items_estimated_minutes_check CHECK (estimated_minutes > 0),
    ADD CONSTRAINT path_items_group_depth_check CHECK (cardinality(group_path) <= 2);

-- A roadmap item's progress key is unique per item, so forks never share progress.
CREATE UNIQUE INDEX path_items_roadmap_tag_idx ON path_items (topic_tag) WHERE topic_tag LIKE 'rm:%';

DROP TABLE IF EXISTS roadmap_module_progress;
DROP TABLE IF EXISTS roadmaps;

-- Roadmaps used to need only practice.use; they now need content.paths (plus practice.use to generate).
-- Make sure nobody loses access: every role and per-user override holding practice.use also gets content.paths.
INSERT INTO role_permissions (role_id, permission_id)
SELECT rp.role_id, sh.id
FROM role_permissions rp
JOIN permissions pu ON pu.id = rp.permission_id AND pu.code = 'practice.use'
CROSS JOIN (SELECT id FROM permissions WHERE code = 'content.paths') sh
ON CONFLICT DO NOTHING;

INSERT INTO user_permission_overrides (user_id, org_id, permission_id, granted_by, granted_at)
SELECT o.user_id, o.org_id, sh.id, o.granted_by, o.granted_at
FROM user_permission_overrides o
JOIN permissions pu ON pu.id = o.permission_id AND pu.code = 'practice.use'
CROSS JOIN (SELECT id FROM permissions WHERE code = 'content.paths') sh
ON CONFLICT DO NOTHING;

-- ── Wire names: feature key and assignment content type ─────────────────────────────────────────────────────
UPDATE org_feature_flags  SET feature_key = 'path_tracker' WHERE feature_key = 'sheet_tracker';
UPDATE user_feature_flags SET feature_key = 'path_tracker' WHERE feature_key = 'sheet_tracker';
UPDATE plan_limits        SET feature_key = 'path_tracker' WHERE feature_key = 'sheet_tracker';
UPDATE usage_counters     SET feature_key = 'path_tracker' WHERE feature_key = 'sheet_tracker';

ALTER TABLE content_assignments DROP CONSTRAINT content_assignments_content_type_check;
DELETE FROM content_assignments WHERE content_type = 'roadmap';
UPDATE content_assignments SET content_type = 'path' WHERE content_type = 'sheet';
ALTER TABLE content_assignments ADD CONSTRAINT content_assignments_content_type_check
    CHECK (content_type IN ('assessment', 'course', 'lab', 'path'));
