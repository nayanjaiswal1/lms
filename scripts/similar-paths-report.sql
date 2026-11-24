-- Read-only report: pairs of live paths one user owns whose titles look alike (pg_trgm >= 0.6, the
-- threshold paths.CreatePathUnique blocks at) or that share many item titles, so they can be merged by hand
-- (combine_paths, then delete_path). Changes nothing. Safe to re-run:
--   psql "$DATABASE_URL" -f scripts/similar-paths-report.sql
WITH owned AS (
  SELECT us.user_id, s.id, s.name, s.slug, s.created_at,
         (SELECT COUNT(*) FROM path_items si WHERE si.path_id = s.id) AS items
  FROM user_paths us
  JOIN paths s ON s.id = us.path_id AND s.deleted_at IS NULL
  WHERE us.role = 'owner'
),
pairs AS (
  SELECT a.user_id, a.id AS a_id, a.slug AS a_slug, a.name AS a_name, a.items AS a_items,
         b.id AS b_id, b.slug AS b_slug, b.name AS b_name, b.items AS b_items,
         similarity(a.name, b.name) AS title_similarity,
         (SELECT COUNT(*) FROM (
            SELECT lower(title) FROM path_items WHERE path_id = a.id
            INTERSECT
            SELECT lower(title) FROM path_items WHERE path_id = b.id) shared) AS shared_items
  FROM owned a
  JOIN owned b ON b.user_id = a.user_id AND a.id < b.id
)
SELECT user_id, a_slug, a_name, a_items, b_slug, b_name, b_items,
       round(title_similarity::numeric, 2) AS title_similarity, shared_items
FROM pairs
WHERE title_similarity >= 0.6
   OR (shared_items >= 3 AND shared_items::float / GREATEST(LEAST(a_items, b_items), 1) >= 0.5)
ORDER BY user_id, title_similarity DESC, shared_items DESC;
