DROP TABLE IF EXISTS course_assets;
DELETE FROM usage_counters WHERE feature_key = 'storage_bytes';
DELETE FROM plan_limits WHERE feature_key = 'storage_bytes';
ALTER TABLE plan_limits DROP CONSTRAINT plan_limits_period_check;
ALTER TABLE plan_limits ADD CONSTRAINT plan_limits_period_check
    CHECK (period = ANY (ARRAY['day'::text, 'month'::text, 'concurrent'::text]));
ALTER TABLE plan_limits ALTER COLUMN numeric_value TYPE integer;
