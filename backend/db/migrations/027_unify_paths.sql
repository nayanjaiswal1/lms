-- migrate-lint: allow-destructive paths.kind is dropped; every path already has its kind implied by goal_description, and app code switches in the same deploy
-- A roadmap is just a path that was generated from a goal: the kind column and its per-kind column rules go,
-- every path carries a status and is soft-deleted through deleted_at. A path was AI-generated when
-- goal_description is set. Every step is guarded so a re-run is a no-op.

ALTER TABLE paths DROP CONSTRAINT IF EXISTS paths_kind_columns_check;
ALTER TABLE paths DROP CONSTRAINT IF EXISTS paths_kind_check;
DROP INDEX IF EXISTS paths_roadmap_owner_idx;
DROP INDEX IF EXISTS paths_roadmap_public_idx;

UPDATE paths SET status = 'active' WHERE status IS NULL;
ALTER TABLE paths ALTER COLUMN status SET DEFAULT 'active', ALTER COLUMN status SET NOT NULL;

-- Generation fields come together: all set on a generated path, none on a hand-made one.
ALTER TABLE paths DROP CONSTRAINT IF EXISTS paths_generated_columns_check;
ALTER TABLE paths ADD CONSTRAINT paths_generated_columns_check
    CHECK ((goal_description IS NOT NULL) = (mode IS NOT NULL));

CREATE OR REPLACE FUNCTION public.apply_path_icons() RETURNS void
    LANGUAGE plpgsql
    AS $$
BEGIN
  UPDATE paths
     SET icon = icon_for_topic(name || ' ' || coalesce(category, ''), CASE WHEN goal_description IS NOT NULL THEN 'map' ELSE 'list-checks' END)
   WHERE icon IS NULL AND deleted_at IS NULL;

  -- Groups: a hand-made path's topics are its items' categories; a generated path's are its phases (the group_meta keys without "/").
  WITH groups AS (
    SELECT p.id, x.key
      FROM paths p
      CROSS JOIN LATERAL (
        SELECT DISTINCT category AS key FROM path_items WHERE path_id = p.id AND category IS NOT NULL AND p.goal_description IS NULL
        UNION
        SELECT k FROM jsonb_object_keys(COALESCE(p.group_meta, '{}')) k WHERE p.goal_description IS NOT NULL AND k NOT LIKE '%/%'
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

CREATE INDEX IF NOT EXISTS paths_owner_status_idx ON paths USING btree (created_by, status) WHERE (deleted_at IS NULL);
CREATE INDEX IF NOT EXISTS paths_public_idx ON paths USING btree (created_at DESC) WHERE (is_public AND deleted_at IS NULL);

ALTER TABLE paths DROP COLUMN IF EXISTS kind;
