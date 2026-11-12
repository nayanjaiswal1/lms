-- Cached embedding of a path item, course module or journal entry (source_type names which), one row per
-- embedding model. The AI connector compares them in Go to spot content the student already has under other
-- words (internal/mcpconnect/related.go). No owner columns: every read joins from the caller's own rows.
-- real[] instead of pgvector: the images are stock postgres:16-alpine, and a user's rows are few enough to scan.
CREATE TABLE IF NOT EXISTS content_embeddings (
    source_type text NOT NULL,
    source_id uuid NOT NULL,
    model text NOT NULL,
    content_hash text NOT NULL,
    embedding real[] NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (source_type, source_id, model)
);
