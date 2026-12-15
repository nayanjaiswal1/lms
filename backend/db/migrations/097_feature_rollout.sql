ALTER TABLE feature_group_features
    ADD COLUMN rollout_pct smallint NOT NULL DEFAULT 0
    CONSTRAINT feature_group_features_rollout_pct CHECK (rollout_pct BETWEEN 0 AND 100);

CREATE FUNCTION feature_rollout_bucket(p_user uuid, p_key text) RETURNS integer
    LANGUAGE sql IMMUTABLE PARALLEL SAFE
    AS $$ SELECT ('x' || substr(md5(p_user::text || ':' || p_key), 1, 7))::bit(28)::integer % 100 $$;
