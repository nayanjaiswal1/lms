-- Concept links: which course content (a lesson, a question, a saved note, a path item) covers a
-- learner's concept. Progress, mastery and revision stay on the concept (user_concept_state,
-- concept_attempts, srs_items); a link only lets every course that teaches it show the same state.
-- ref_id points at rows of different tables chosen by ref_type, so it carries no foreign key;
-- readers join the target and skip links whose row is gone.
CREATE TABLE IF NOT EXISTS concept_links (
    user_id uuid NOT NULL,
    concept_key text NOT NULL,
    ref_type text NOT NULL,
    ref_id uuid NOT NULL,
    source text DEFAULT 'mcp'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT concept_links_pkey PRIMARY KEY (user_id, concept_key, ref_type, ref_id),
    CONSTRAINT concept_links_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT concept_links_ref_type_check CHECK (ref_type = ANY (ARRAY['module'::text, 'question'::text, 'annotation'::text, 'path_item'::text])),
    CONSTRAINT concept_links_source_check CHECK (source = ANY (ARRAY['mcp'::text, 'manual'::text, 'backfill'::text]))
);
-- Reverse lookup: the concepts a lesson, question or note covers.
CREATE INDEX IF NOT EXISTS idx_concept_links_ref ON concept_links USING btree (user_id, ref_type, ref_id);
