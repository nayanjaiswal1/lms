-- Concept notebook: dated, de-duplicated sections of knowledge about one concept
-- (explanations, examples, gotchas, Q&A, problems, session summaries), written by
-- AI clients through record_knowledge. subject is the concept's cluster_key. The
-- unique fingerprint stops an exact repeat; near-duplicates (trigram similarity)
-- are checked in the write path, scoped by the (user_id, concept_key) index.
CREATE TABLE IF NOT EXISTS concept_sections (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    subject text NOT NULL,
    concept_key text NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    fingerprint text NOT NULL,
    source text DEFAULT 'mcp'::text NOT NULL,
    conn_id text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT concept_sections_pkey PRIMARY KEY (id),
    CONSTRAINT concept_sections_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT concept_sections_kind_check CHECK (kind = ANY (ARRAY['explanation'::text, 'example'::text, 'gotcha'::text, 'qa'::text, 'problem'::text, 'session'::text]))
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_concept_sections_fp ON concept_sections USING btree (user_id, concept_key, fingerprint);
CREATE INDEX IF NOT EXISTS idx_concept_sections_subject ON concept_sections USING btree (user_id, subject, concept_key, created_at DESC);
