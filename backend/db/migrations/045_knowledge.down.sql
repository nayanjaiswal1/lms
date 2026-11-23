ALTER TABLE user_profiles DROP COLUMN IF EXISTS learning;
ALTER TABLE user_paths
    DROP CONSTRAINT IF EXISTS user_paths_importance_check,
    DROP COLUMN IF EXISTS importance,
    DROP COLUMN IF EXISTS goal_date;
DROP INDEX IF EXISTS idx_srs_items_point;
DELETE FROM srs_items WHERE subject_type = 'point';
ALTER TABLE srs_items DROP CONSTRAINT IF EXISTS srs_items_subject_type_check;
ALTER TABLE srs_items ADD CONSTRAINT srs_items_subject_type_check CHECK ((subject_type = ANY (ARRAY['card'::text, 'problem'::text])));
DROP TABLE IF EXISTS user_concept_state;
DROP TABLE IF EXISTS concept_attempts;
