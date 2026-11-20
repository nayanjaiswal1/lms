-- Content pipeline M1: immutable, digest-addressed course releases.
-- Existing rows stay valid: courses default to source 'legacy' and every new
-- release_id column is nullable (NULL = not pinned to a bundle release).

CREATE TABLE content_releases (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    course_id uuid NOT NULL,
    digest text NOT NULL,
    manifest jsonb NOT NULL,
    status text DEFAULT 'draft'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT content_releases_pkey PRIMARY KEY (id),
    CONSTRAINT content_releases_course_digest_key UNIQUE (course_id, digest),
    -- lets child tables prove a release belongs to the same course as the row pointing at it
    CONSTRAINT content_releases_id_course_key UNIQUE (id, course_id),
    CONSTRAINT content_releases_status_check CHECK (status = ANY (ARRAY['draft'::text, 'verified'::text, 'yanked'::text])),
    CONSTRAINT content_releases_digest_check CHECK (length(digest) > 0),
    CONSTRAINT content_releases_course_id_fkey FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE CASCADE
);
CREATE INDEX idx_content_releases_course_created ON content_releases USING btree (course_id, created_at DESC);

CREATE TABLE content_blobs (
    digest text NOT NULL,
    size bigint NOT NULL,
    storage_key text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    last_pinned_at timestamp with time zone,
    CONSTRAINT content_blobs_pkey PRIMARY KEY (digest),
    CONSTRAINT content_blobs_size_check CHECK (size >= 0)
);

-- release_id NULL = the org tracks the latest verified release of the course.
CREATE TABLE org_course_pins (
    org_id uuid NOT NULL,
    course_id uuid NOT NULL,
    release_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT org_course_pins_pkey PRIMARY KEY (org_id, course_id),
    CONSTRAINT org_course_pins_org_id_fkey FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT org_course_pins_course_id_fkey FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE CASCADE,
    CONSTRAINT org_course_pins_release_fkey FOREIGN KEY (release_id, course_id) REFERENCES content_releases(id, course_id) ON DELETE RESTRICT
);
CREATE INDEX idx_org_course_pins_course ON org_course_pins USING btree (course_id);
CREATE INDEX idx_org_course_pins_release ON org_course_pins USING btree (release_id) WHERE (release_id IS NOT NULL);

ALTER TABLE courses
    ADD COLUMN source text DEFAULT 'legacy'::text NOT NULL,
    ADD CONSTRAINT courses_source_check CHECK (source = ANY (ARRAY['legacy'::text, 'bundle'::text]));

ALTER TABLE enrollments
    ADD COLUMN release_id uuid,
    ADD CONSTRAINT enrollments_release_fkey FOREIGN KEY (release_id, course_id) REFERENCES content_releases(id, course_id) ON DELETE RESTRICT;
CREATE INDEX idx_enrollments_release ON enrollments USING btree (release_id) WHERE (release_id IS NOT NULL);

ALTER TABLE lab_sessions
    ADD COLUMN release_id uuid,
    ADD CONSTRAINT lab_sessions_release_id_fkey FOREIGN KEY (release_id) REFERENCES content_releases(id) ON DELETE RESTRICT;
CREATE INDEX idx_lab_sessions_release ON lab_sessions USING btree (release_id) WHERE (release_id IS NOT NULL);
