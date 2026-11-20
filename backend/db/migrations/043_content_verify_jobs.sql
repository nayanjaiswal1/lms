-- Tenant bundle verification queue. Multi-replica safe: workers claim rows with
-- SELECT ... FOR UPDATE SKIP LOCKED under a per-tenant running cap, and the
-- finished outcome (state, error, result) is kept here for the status endpoint.
CREATE TABLE content_verify_jobs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    release_id uuid NOT NULL,
    state text DEFAULT 'queued'::text NOT NULL,
    error text,
    result jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    claimed_at timestamp with time zone,
    finished_at timestamp with time zone,
    CONSTRAINT content_verify_jobs_pkey PRIMARY KEY (id),
    CONSTRAINT content_verify_jobs_state_check CHECK (state = ANY (ARRAY['queued'::text, 'running'::text, 'done'::text, 'failed'::text])),
    CONSTRAINT content_verify_jobs_org_id_fkey FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT content_verify_jobs_release_id_fkey FOREIGN KEY (release_id) REFERENCES content_releases(id) ON DELETE RESTRICT
);
-- One live job per release: a double click or a second replica cannot queue a duplicate.
CREATE UNIQUE INDEX uq_content_verify_jobs_active_release ON content_verify_jobs USING btree (release_id)
    WHERE (state = ANY (ARRAY['queued'::text, 'running'::text]));
CREATE INDEX idx_content_verify_jobs_claim ON content_verify_jobs USING btree (created_at) WHERE (state = 'queued'::text);
CREATE INDEX idx_content_verify_jobs_org_state ON content_verify_jobs USING btree (org_id, state);
CREATE INDEX idx_content_verify_jobs_release ON content_verify_jobs USING btree (release_id, created_at DESC);
