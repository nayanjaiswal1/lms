-- migrate-lint: allow-destructive removes the rollout percentage added in 097; explicit group members keep their preview access
DROP FUNCTION IF EXISTS feature_rollout_bucket(uuid, text);
ALTER TABLE feature_group_features DROP COLUMN IF EXISTS rollout_pct;
