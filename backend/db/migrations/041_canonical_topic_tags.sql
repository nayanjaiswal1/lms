-- 041_canonical_topic_tags.sql
-- Items added to a custom list got a topic_tag of "<title-slug>-<8 random hex>", so their progress never matched the
-- same problem on a system list ("two-sum"). Rewrites those tags to the canonical one (the LeetCode slug from the
-- URL, else the title slug) in path_items and in every user's progress, keeping the most advanced progress when a
-- user already has both.

ALTER TABLE user_problem_reviews DROP CONSTRAINT user_problem_reviews_user_id_topic_tag_fkey;
ALTER TABLE user_problem_reviews ADD CONSTRAINT user_problem_reviews_user_id_topic_tag_fkey
    FOREIGN KEY (user_id, topic_tag) REFERENCES user_problem_progress (user_id, topic_tag) ON DELETE CASCADE ON UPDATE CASCADE;

CREATE TEMP TABLE tag_remap ON COMMIT DROP AS
SELECT DISTINCT ON (pi.topic_tag) pi.topic_tag AS old_tag,
       COALESCE(lower((regexp_match(pi.external_url, '^https?://(?:www\.)?leetcode\.com/problems/([A-Za-z0-9-]+)', 'i'))[1]),
                regexp_replace(pi.topic_tag, '-[0-9a-f]{8}$', '')) AS new_tag
  FROM path_items pi
  JOIN paths p ON p.id = pi.path_id
 WHERE p.kind = 'list' AND NOT p.is_system AND pi.topic_tag ~ '-[0-9a-f]{8}$'
 ORDER BY pi.topic_tag, (pi.external_url ~* 'leetcode\.com/problems/') DESC;
DELETE FROM tag_remap WHERE new_tag = '' OR new_tag = old_tag;

-- A user with several old tags for one problem (added to two custom lists): keep the most advanced one.
DELETE FROM user_problem_progress upp
 USING (SELECT u.user_id, u.topic_tag,
               ROW_NUMBER() OVER (PARTITION BY u.user_id, m.new_tag
                                  ORDER BY (u.status = 'todo'), u.solved_at NULLS LAST, u.topic_tag) AS rn
          FROM user_problem_progress u JOIN tag_remap m ON m.old_tag = u.topic_tag) x
 WHERE upp.user_id = x.user_id AND upp.topic_tag = x.topic_tag AND x.rn > 1;

-- A user who already has the canonical row: an untouched one yields to real progress, otherwise the old row goes.
DELETE FROM user_problem_progress n
 USING tag_remap m, user_problem_progress o
 WHERE n.topic_tag = m.new_tag AND o.topic_tag = m.old_tag AND o.user_id = n.user_id
   AND n.status = 'todo' AND o.status <> 'todo';
DELETE FROM user_problem_progress o
 USING tag_remap m, user_problem_progress n
 WHERE o.topic_tag = m.old_tag AND n.topic_tag = m.new_tag AND n.user_id = o.user_id;

UPDATE user_problem_progress upp SET topic_tag = m.new_tag FROM tag_remap m WHERE upp.topic_tag = m.old_tag;
UPDATE path_items pi SET topic_tag = m.new_tag FROM tag_remap m WHERE pi.topic_tag = m.old_tag;
