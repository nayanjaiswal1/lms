-- Knowledge memory: what a learner knows, per concept key point, across every channel.
-- concept_attempts is the append-only source of truth; user_concept_state is a cache
-- the app rebuilds from it. Question and answer text is never stored, only q_fp + a short
-- error signature.
CREATE TABLE concept_attempts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid,
    concept_key text NOT NULL,
    point_key text NOT NULL,
    outcome text NOT NULL,
    level smallint DEFAULT 0 NOT NULL,
    quality smallint DEFAULT 0 NOT NULL,
    source text NOT NULL,
    conn_id text,
    idem_key text,
    q_fp text,
    err_type text,
    err_sig character varying(120),
    occurred_at timestamp with time zone NOT NULL,
    recorded_at timestamp with time zone DEFAULT now() NOT NULL,
    voided_at timestamp with time zone,
    CONSTRAINT concept_attempts_pkey PRIMARY KEY (id),
    CONSTRAINT concept_attempts_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT concept_attempts_outcome_check CHECK (outcome = ANY (ARRAY['hit'::text, 'miss'::text, 'taught'::text, 'known'::text, 'reset'::text, 'suppress'::text])),
    CONSTRAINT concept_attempts_level_check CHECK (level >= 0 AND level <= 4),
    CONSTRAINT concept_attempts_quality_check CHECK (quality >= 0 AND quality <= 3),
    CONSTRAINT concept_attempts_source_check CHECK (source = ANY (ARRAY['mcp'::text, 'practice'::text, 'round'::text, 'coding'::text, 'revision'::text, 'mistake'::text, 'manual'::text, 'backfill'::text])),
    CONSTRAINT concept_attempts_err_type_check CHECK (err_type IS NULL OR err_type = ANY (ARRAY['misconception'::text, 'forgot'::text, 'confused'::text, 'syntax'::text, 'edge_case'::text, 'other'::text]))
);
CREATE UNIQUE INDEX idx_concept_attempts_idem ON concept_attempts USING btree (user_id, idem_key, concept_key, point_key) WHERE (idem_key IS NOT NULL);
CREATE INDEX idx_concept_attempts_point ON concept_attempts USING btree (user_id, concept_key, point_key, occurred_at);
CREATE INDEX idx_concept_attempts_qfp ON concept_attempts USING btree (user_id, q_fp) WHERE (q_fp IS NOT NULL);

CREATE TABLE user_concept_state (
    user_id uuid NOT NULL,
    concept_key text NOT NULL,
    point_key text NOT NULL,
    label text NOT NULL,
    cluster_key text NOT NULL,
    ref integer NOT NULL,
    level smallint DEFAULT 0 NOT NULL,
    status text DEFAULT 'new'::text NOT NULL,
    miss_streak integer DEFAULT 0 NOT NULL,
    hits integer DEFAULT 0 NOT NULL,
    misses integer DEFAULT 0 NOT NULL,
    last_err_type text,
    last_err_sig character varying(120),
    rollup character varying(200) DEFAULT ''::character varying NOT NULL,
    last_seen_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT user_concept_state_pkey PRIMARY KEY (user_id, concept_key, point_key),
    CONSTRAINT user_concept_state_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT user_concept_state_level_check CHECK (level >= 0 AND level <= 4),
    CONSTRAINT user_concept_state_status_check CHECK (status = ANY (ARRAY['new'::text, 'learning'::text, 'gap'::text, 'stuck'::text, 'taught'::text, 'fixed'::text, 'mastered'::text, 'known'::text, 'suppressed'::text]))
);
CREATE UNIQUE INDEX idx_user_concept_state_ref ON user_concept_state USING btree (user_id, ref);
CREATE INDEX idx_user_concept_state_status ON user_concept_state USING btree (user_id, status);
CREATE INDEX idx_user_concept_state_cluster ON user_concept_state USING btree (user_id, cluster_key);
CREATE INDEX idx_user_concept_state_label_trgm ON user_concept_state USING gin (label gin_trgm_ops);

-- Spaced repetition for a point lives in srs_items next to cards and problems:
-- subject_id = concept_key || '/' || point_key.
ALTER TABLE srs_items DROP CONSTRAINT IF EXISTS srs_items_subject_type_check;
ALTER TABLE srs_items ADD CONSTRAINT srs_items_subject_type_check CHECK ((subject_type = ANY (ARRAY['card'::text, 'problem'::text, 'point'::text]))) NOT VALID;
ALTER TABLE srs_items VALIDATE CONSTRAINT srs_items_subject_type_check;
CREATE UNIQUE INDEX idx_srs_items_point ON srs_items USING btree (user_id, subject_id) WHERE (subject_type = 'point'::text);

-- Goal date and weight feed the review ranking.
ALTER TABLE user_paths
    ADD COLUMN goal_date date,
    ADD COLUMN importance smallint DEFAULT 2 NOT NULL,
    ADD CONSTRAINT user_paths_importance_check CHECK (importance >= 1 AND importance <= 3);

-- Learning preferences (daily_review_cap, session_targets, max_consecutive_fails,
-- returning_after_days); empty object means defaults. Validated in profile.
ALTER TABLE user_profiles ADD COLUMN learning jsonb DEFAULT '{}'::jsonb NOT NULL;
