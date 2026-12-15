CREATE TABLE tutor_memory (
    org_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    enabled boolean NOT NULL DEFAULT true,
    summary text NOT NULL DEFAULT '' CHECK (char_length(summary) <= 2000),
    weak_topics text[] NOT NULL DEFAULT '{}' CHECK (cardinality(weak_topics) <= 10),
    merged_until timestamp with time zone,
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, user_id)
);

CREATE INDEX idx_tutor_memory_user ON tutor_memory (user_id);
