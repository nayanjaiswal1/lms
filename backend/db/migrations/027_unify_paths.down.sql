ALTER TABLE paths ADD COLUMN IF NOT EXISTS kind text DEFAULT 'list'::text NOT NULL;

UPDATE paths SET kind = 'roadmap' WHERE goal_description IS NOT NULL;
DELETE FROM paths WHERE kind = 'list' AND deleted_at IS NOT NULL;
UPDATE paths SET status = NULL WHERE kind = 'list';
ALTER TABLE paths ALTER COLUMN status DROP NOT NULL, ALTER COLUMN status DROP DEFAULT;

ALTER TABLE paths DROP CONSTRAINT IF EXISTS paths_generated_columns_check;
ALTER TABLE paths ADD CONSTRAINT paths_kind_check CHECK ((kind = ANY (ARRAY['list'::text, 'roadmap'::text])));
ALTER TABLE paths ADD CONSTRAINT paths_kind_columns_check CHECK ((((kind = 'list'::text) AND (mode IS NULL) AND (status IS NULL) AND (goal_description IS NULL) AND (target_role IS NULL) AND (skill_level IS NULL) AND (timeframe_weeks IS NULL) AND (generation_error IS NULL) AND (generated_at IS NULL) AND (deleted_at IS NULL)) OR ((kind = 'roadmap'::text) AND (mode IS NOT NULL) AND (status IS NOT NULL) AND (goal_description IS NOT NULL))));

DROP INDEX IF EXISTS paths_owner_status_idx;
DROP INDEX IF EXISTS paths_public_idx;
CREATE INDEX paths_roadmap_owner_idx ON paths USING btree (created_by, status) WHERE ((kind = 'roadmap'::text) AND (deleted_at IS NULL));
CREATE INDEX paths_roadmap_public_idx ON paths USING btree (created_at DESC) WHERE ((kind = 'roadmap'::text) AND is_public AND (deleted_at IS NULL));

CREATE OR REPLACE FUNCTION public.apply_path_icons() RETURNS void
    LANGUAGE plpgsql
    AS $$
BEGIN
  UPDATE paths
     SET icon = icon_for_topic(name || ' ' || coalesce(category, ''), CASE kind WHEN 'roadmap' THEN 'map' ELSE 'list-checks' END)
   WHERE icon IS NULL AND deleted_at IS NULL;

  WITH groups AS (
    SELECT p.id, x.key
      FROM paths p
      CROSS JOIN LATERAL (
        SELECT DISTINCT category AS key FROM path_items WHERE path_id = p.id AND category IS NOT NULL AND p.kind = 'list'
        UNION
        SELECT k FROM jsonb_object_keys(COALESCE(p.group_meta, '{}')) k WHERE p.kind = 'roadmap' AND k NOT LIKE '%/%'
      ) x
     WHERE p.deleted_at IS NULL
  ), merged AS (
    SELECT g.id,
           jsonb_object_agg(g.key, COALESCE(p.group_meta -> g.key, '{}'::jsonb)
                                   || jsonb_build_object('icon', icon_for_topic(g.key, 'book-open'))) AS meta
      FROM groups g JOIN paths p ON p.id = g.id
     WHERE COALESCE(p.group_meta -> g.key ->> 'icon', '') = ''
     GROUP BY g.id
  )
  UPDATE paths p SET group_meta = COALESCE(p.group_meta, '{}') || m.meta FROM merged m WHERE p.id = m.id;
END
$$;
