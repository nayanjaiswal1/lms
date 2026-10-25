-- 033_icon_word_match.sql
-- "Roadmap" ended in "map" and took the hash-map icon. Match whole words for map and set, and redo the icons that
-- word wrongly gave.
CREATE OR REPLACE FUNCTION icon_for_topic(t text, fallback text) RETURNS text LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE
    WHEN t ~* 'system design|architecture|distributed|network|protocol' THEN 'network'
    WHEN t ~* 'linked list|link' THEN 'link'
    WHEN t ~* 'graph' THEN 'network'
    WHEN t ~* '\m(tree|trie|heap|git)\M|branch' THEN 'git-branch'
    WHEN t ~* 'dynamic|\mdp\M|memoi' THEN 'brain'
    WHEN t ~* 'array|string|matrix' THEN 'layers'
    WHEN t ~* 'hash|\mmap\M|\mset\M' THEN 'link'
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

UPDATE paths SET icon = NULL WHERE icon = 'link' AND name ~* 'roadmap';
SELECT apply_path_icons();
