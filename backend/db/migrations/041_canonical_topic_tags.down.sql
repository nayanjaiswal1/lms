-- 041_canonical_topic_tags.down.sql
-- The old random-suffixed tags are not recoverable; only the FK change is reverted.
ALTER TABLE user_problem_reviews DROP CONSTRAINT user_problem_reviews_user_id_topic_tag_fkey;
ALTER TABLE user_problem_reviews ADD CONSTRAINT user_problem_reviews_user_id_topic_tag_fkey
    FOREIGN KEY (user_id, topic_tag) REFERENCES user_problem_progress (user_id, topic_tag) ON DELETE CASCADE;
