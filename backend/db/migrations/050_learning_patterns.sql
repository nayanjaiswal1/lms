-- Weekly learning patterns: one small snapshot row per learner, rewritten by the
-- knowledge.patterns job from concept_attempts and user_concept_state (no AI).
-- patterns holds recurring_errors, repeat_misses and idle_subjects, each capped.
CREATE TABLE IF NOT EXISTS user_learning_patterns (
    user_id uuid NOT NULL,
    patterns jsonb DEFAULT '{}'::jsonb NOT NULL,
    computed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT user_learning_patterns_pkey PRIMARY KEY (user_id),
    CONSTRAINT user_learning_patterns_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
