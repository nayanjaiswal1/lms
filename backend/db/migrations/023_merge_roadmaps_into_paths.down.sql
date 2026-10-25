-- 023_merge_roadmaps_into_paths.down.sql
-- Restores the roadmaps tables (empty), drops the roadmap columns and renames paths back to sheets. Roadmap
-- paths and their items are deleted; the content.sheets grants made by the up migration are kept (harmless).

DELETE FROM paths WHERE kind = 'roadmap';

DROP INDEX IF EXISTS path_items_roadmap_tag_idx;
ALTER TABLE path_items
    DROP COLUMN group_path,
    DROP COLUMN description,
    DROP COLUMN item_type,
    DROP COLUMN resource_type,
    DROP COLUMN resource_id,
    DROP COLUMN estimated_minutes;

DROP INDEX IF EXISTS paths_roadmap_owner_idx;
DROP INDEX IF EXISTS paths_roadmap_public_idx;
ALTER TABLE paths
    DROP COLUMN kind,
    DROP COLUMN org_id,
    DROP COLUMN is_public,
    DROP COLUMN mode,
    DROP COLUMN status,
    DROP COLUMN goal_description,
    DROP COLUMN target_role,
    DROP COLUMN skill_level,
    DROP COLUMN timeframe_weeks,
    DROP COLUMN focus_areas,
    DROP COLUMN generation_error,
    DROP COLUMN generated_at,
    DROP COLUMN deleted_at,
    DROP COLUMN group_meta;

CREATE TABLE roadmaps (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid,
    title text NOT NULL,
    mode text DEFAULT 'generated'::text NOT NULL,
    status text DEFAULT 'generating'::text NOT NULL,
    is_public boolean DEFAULT false NOT NULL,
    goal_description text NOT NULL,
    target_role text,
    skill_level text,
    timeframe_weeks integer,
    focus_areas jsonb DEFAULT '[]'::jsonb NOT NULL,
    generation_error text,
    generated_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    structure jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT roadmaps_goal_description_check CHECK (((length(goal_description) >= 1) AND (length(goal_description) <= 2000))),
    CONSTRAINT roadmaps_mode_check CHECK ((mode = ANY (ARRAY['generated'::text, 'defined'::text]))),
    CONSTRAINT roadmaps_status_check CHECK ((status = ANY (ARRAY['generating'::text, 'active'::text, 'completed'::text, 'archived'::text, 'failed'::text]))),
    CONSTRAINT roadmaps_timeframe_weeks_check CHECK (((timeframe_weeks IS NULL) OR ((timeframe_weeks > 0) AND (timeframe_weeks <= 104)))),
    CONSTRAINT roadmaps_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200))),
    CONSTRAINT roadmaps_pkey PRIMARY KEY (id),
    CONSTRAINT roadmaps_org_id_fkey FOREIGN KEY (org_id) REFERENCES organizations (id) ON DELETE SET NULL,
    CONSTRAINT roadmaps_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);

CREATE TABLE roadmap_module_progress (
    roadmap_id uuid NOT NULL,
    module_key uuid NOT NULL,
    completed_at timestamp with time zone,
    CONSTRAINT roadmap_module_progress_pkey PRIMARY KEY (roadmap_id, module_key),
    CONSTRAINT roadmap_module_progress_roadmap_id_fkey FOREIGN KEY (roadmap_id) REFERENCES roadmaps (id) ON DELETE CASCADE
);

CREATE INDEX roadmaps_public_idx ON roadmaps USING btree (created_at DESC) WHERE (is_public AND (deleted_at IS NULL));
CREATE INDEX roadmaps_user_status_idx ON roadmaps USING btree (user_id, status) WHERE (deleted_at IS NULL);

-- ── Wire names ─────────────────────────────────────────────────────────────────────────────────────────────
ALTER TABLE content_assignments DROP CONSTRAINT content_assignments_content_type_check;
UPDATE content_assignments SET content_type = 'sheet' WHERE content_type = 'path';
ALTER TABLE content_assignments ADD CONSTRAINT content_assignments_content_type_check
    CHECK (content_type IN ('assessment', 'course', 'lab', 'sheet', 'roadmap'));
UPDATE usage_counters     SET feature_key = 'sheet_tracker' WHERE feature_key = 'path_tracker';
UPDATE plan_limits        SET feature_key = 'sheet_tracker' WHERE feature_key = 'path_tracker';
UPDATE user_feature_flags SET feature_key = 'sheet_tracker' WHERE feature_key = 'path_tracker';
UPDATE org_feature_flags  SET feature_key = 'sheet_tracker' WHERE feature_key = 'path_tracker';

-- ── Rename paths -> sheets ───────────────────────────────────────────────────────────────────────────────────
UPDATE permissions SET code = 'content.sheets', name = 'Sheet Tracker', description = 'Access DSA sheet trackers'
 WHERE code = 'content.paths';

DO $$
DECLARE r record;
BEGIN
    FOR r IN SELECT conrelid::regclass::text AS tbl, conname FROM pg_constraint
              WHERE conrelid IN ('paths'::regclass, 'path_items'::regclass, 'user_paths'::regclass, 'user_path_preferences'::regclass)
                AND conname LIKE '%path%' LOOP
        EXECUTE format('ALTER TABLE %s RENAME CONSTRAINT %I TO %I', r.tbl, r.conname, replace(r.conname, 'path', 'sheet'));
    END LOOP;
    FOR r IN SELECT i.indexname FROM pg_indexes i
              WHERE i.schemaname = current_schema()
                AND i.tablename IN ('paths', 'path_items', 'user_paths', 'user_path_preferences')
                AND i.indexname LIKE '%path%' LOOP
        EXECUTE format('ALTER INDEX %I RENAME TO %I', r.indexname, replace(r.indexname, 'path', 'sheet'));
    END LOOP;
END $$;

ALTER TABLE paths RENAME COLUMN source_path_ids TO source_sheet_ids;
ALTER TABLE user_paths RENAME COLUMN path_id TO sheet_id;
ALTER TABLE path_items RENAME COLUMN path_id TO sheet_id;
ALTER TABLE user_path_preferences RENAME TO user_sheet_preferences;
ALTER TABLE user_paths RENAME TO user_sheets;
ALTER TABLE path_items RENAME TO sheet_items;
ALTER TABLE paths RENAME TO sheets;
