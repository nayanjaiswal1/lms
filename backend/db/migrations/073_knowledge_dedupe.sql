-- One copy of each piece of knowledge (docs/knowledge-dedupe.md).
-- knowledge_versions: earlier states of journal entries and path-item notes, plus merge snapshots, so every
--   edit and merge can be undone. ref_id is text because topic notes are keyed by topic_tag.
-- duplicate_candidates: pairs the scanner or a write flagged as maybe-the-same, waiting for the user.
--   a_id < b_id keeps one row per unordered pair; dismissed rows stay so a pair is never suggested again.
-- category_aliases: variant spellings the user merged, so later writes snap to the kept name.
CREATE TABLE IF NOT EXISTS knowledge_versions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    ref_type text NOT NULL,
    ref_id text NOT NULL,
    action text NOT NULL,
    batch_id uuid,
    snapshot jsonb NOT NULL,
    source text DEFAULT 'web'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT knowledge_versions_pkey PRIMARY KEY (id),
    CONSTRAINT knowledge_versions_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT knowledge_versions_ref_type_check CHECK (ref_type = ANY (ARRAY['entry'::text, 'topic_notes'::text, 'path_item'::text, 'category'::text])),
    CONSTRAINT knowledge_versions_action_check CHECK (action = ANY (ARRAY['edit'::text, 'merge'::text, 'restore'::text])),
    CONSTRAINT knowledge_versions_source_check CHECK (source = ANY (ARRAY['web'::text, 'mcp'::text, 'system'::text]))
);
CREATE INDEX IF NOT EXISTS idx_knowledge_versions_ref ON knowledge_versions USING btree (user_id, ref_type, ref_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_knowledge_versions_batch ON knowledge_versions USING btree (batch_id) WHERE (batch_id IS NOT NULL);

CREATE TABLE IF NOT EXISTS duplicate_candidates (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    kind text NOT NULL,
    a_id text NOT NULL,
    b_id text NOT NULL,
    score real NOT NULL,
    reason text NOT NULL,
    detail text DEFAULT ''::text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    merge_batch uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    decided_at timestamp with time zone,
    CONSTRAINT duplicate_candidates_pkey PRIMARY KEY (id),
    CONSTRAINT duplicate_candidates_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT duplicate_candidates_pair_key UNIQUE (user_id, kind, a_id, b_id),
    CONSTRAINT duplicate_candidates_order_check CHECK (a_id < b_id),
    CONSTRAINT duplicate_candidates_kind_check CHECK (kind = ANY (ARRAY['entry'::text, 'path_item'::text, 'category'::text])),
    CONSTRAINT duplicate_candidates_status_check CHECK (status = ANY (ARRAY['pending'::text, 'merged'::text, 'dismissed'::text])),
    CONSTRAINT duplicate_candidates_reason_check CHECK (reason = ANY (ARRAY['same_title'::text, 'similar_title'::text, 'shared_terms'::text, 'similar_meaning'::text, 'same_name'::text, 'similar_name'::text]))
);
CREATE INDEX IF NOT EXISTS idx_duplicate_candidates_pending ON duplicate_candidates USING btree (user_id, score DESC) WHERE (status = 'pending'::text);

CREATE TABLE IF NOT EXISTS category_aliases (
    user_id uuid NOT NULL,
    alias_norm text NOT NULL,
    canonical text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT category_aliases_pkey PRIMARY KEY (user_id, alias_norm),
    CONSTRAINT category_aliases_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- When the scanner last looked at a user's content; the nightly job only rescans users who changed something since.
CREATE TABLE IF NOT EXISTS dedupe_scans (
    user_id uuid NOT NULL,
    scanned_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT dedupe_scans_pkey PRIMARY KEY (user_id),
    CONSTRAINT dedupe_scans_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
