-- 028_path_icons_backfill.sql
-- Gives every existing path and group a fitting icon (names from the allow-list in internal/paths/icons.go).
-- apply_path_icons() only fills what is still empty, so it is safe to call again after new paths are seeded
-- (db/fixtures/path_icons.sql does that on dev startup) and never overwrites a choice a user made.

CREATE FUNCTION icon_for_topic(t text, fallback text) RETURNS text LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE
    WHEN t ~* 'system design|architecture|distributed|network|protocol' THEN 'network'
    WHEN t ~* 'linked list|link' THEN 'link'
    WHEN t ~* 'graph' THEN 'network'
    WHEN t ~* '\m(tree|trie|heap|git)\M|branch' THEN 'git-branch'
    WHEN t ~* 'dynamic|\mdp\M|memoi' THEN 'brain'
    WHEN t ~* 'array|string|matrix' THEN 'layers'
    WHEN t ~* 'hash|map\M|set\M' THEN 'link'
    WHEN t ~* 'pointer|window|binary search|sort' THEN 'target'
    WHEN t ~* 'backtrack|recurs|stack|queue|pipeline|workflow|automation|ci\M' THEN 'workflow'
    WHEN t ~* 'math|bit|number|probab' THEN 'calculator'
    WHEN t ~* 'sql|database|postgres|redis|storage|data' THEN 'database'
    WHEN t ~* 'docker|container|kubernetes|k8s|cloud|aws|deploy|terraform' THEN 'cloud'
    WHEN t ~* 'linux|shell|bash|terminal|command|cli\M' THEN 'terminal'
    WHEN t ~* 'security|auth|crypto|secret' THEN 'shield'
    WHEN t ~* 'server|backend|api\M|devops|infra|sre\M|monitor|observab' THEN 'server'
    WHEN t ~* '\m(ai|ml|llm)\M|machine|python|java|golang|rust|code|dsa|algorithm|leetcode|neetcode|blind|striver|a2z|coding' THEN 'code'
    WHEN t ~* 'interview|career|resume|job|behaviou?ral|hr\M' THEN 'briefcase'
    WHEN t ~* 'review|mock|revision|capstone|project|final|test|debug' THEN 'trophy'
    WHEN t ~* 'design|ui\M|css|frontend|react|web' THEN 'sparkles'
    WHEN t ~* 'setting|config|setup|install|basic|intro|fundamental|foundation|getting started' THEN 'settings'
    ELSE fallback
  END
$$;

CREATE FUNCTION apply_path_icons() RETURNS void LANGUAGE plpgsql AS $$
BEGIN
  UPDATE paths
     SET icon = icon_for_topic(name || ' ' || coalesce(category, ''), CASE kind WHEN 'roadmap' THEN 'map' ELSE 'list-checks' END)
   WHERE icon IS NULL AND deleted_at IS NULL;

  -- Groups: a list's topics are its items' categories; a roadmap's are its phases (the group_meta keys without "/").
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

SELECT apply_path_icons();
