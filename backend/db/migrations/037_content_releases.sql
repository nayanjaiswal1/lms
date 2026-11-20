-- Content pipeline M1: immutable, digest-addressed course releases.
-- Existing rows stay valid: courses default to source 'legacy' and every new
-- release_id column is nullable (NULL = not pinned to a bundle release).

CREATE TABLE content_releases (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    course_id uuid NOT NULL,
    seq integer NOT NULL, -- per-course ordinal, assigned by content_releases_assign_seq
    digest text NOT NULL,
    manifest jsonb NOT NULL,
    status text DEFAULT 'draft'::text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    verified_at timestamp with time zone,
    yanked_at timestamp with time zone,
    yank_reason text,
    CONSTRAINT content_releases_pkey PRIMARY KEY (id),
    CONSTRAINT content_releases_course_digest_key UNIQUE (course_id, digest),
    CONSTRAINT content_releases_course_seq_key UNIQUE (course_id, seq),
    -- lets child tables prove a release belongs to the same course as the row pointing at it
    -- (enrollments/org_course_pins via composite FK; lab_sessions via content_releases_require_verified)
    CONSTRAINT content_releases_id_course_key UNIQUE (id, course_id),
    CONSTRAINT content_releases_status_check CHECK (status = ANY (ARRAY['draft'::text, 'verified'::text, 'yanked'::text])),
    CONSTRAINT content_releases_digest_check CHECK (digest ~ '^sha256:[0-9a-f]{64}$'),
    CONSTRAINT content_releases_manifest_check CHECK (jsonb_typeof(manifest) = 'object'),
    CONSTRAINT content_releases_course_id_fkey FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE RESTRICT,
    CONSTRAINT content_releases_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX idx_content_releases_course_verified_seq ON content_releases USING btree (course_id, seq DESC) WHERE (status = 'verified');

CREATE FUNCTION content_releases_assign_seq() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    -- serialise per course so concurrent inserts cannot pick the same seq
    PERFORM 1 FROM courses WHERE id = NEW.course_id FOR UPDATE;
    SELECT coalesce(max(seq), 0) + 1 INTO NEW.seq FROM content_releases WHERE course_id = NEW.course_id;
    RETURN NEW;
END;
$$;
CREATE TRIGGER content_releases_assign_seq BEFORE INSERT ON content_releases
    FOR EACH ROW EXECUTE FUNCTION content_releases_assign_seq();

CREATE FUNCTION content_releases_guard() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'content_releases are immutable: delete not allowed (yank instead)';
    END IF;
    IF NEW.digest IS DISTINCT FROM OLD.digest
       OR NEW.manifest IS DISTINCT FROM OLD.manifest
       OR NEW.course_id IS DISTINCT FROM OLD.course_id
       OR NEW.seq IS DISTINCT FROM OLD.seq THEN
        RAISE EXCEPTION 'content_releases are immutable: digest, manifest, course_id and seq cannot change';
    END IF;
    IF NEW.status IS DISTINCT FROM OLD.status THEN
        IF (OLD.status, NEW.status) NOT IN (('draft', 'verified'), ('draft', 'yanked'), ('verified', 'yanked')) THEN
            RAISE EXCEPTION 'content_releases: invalid status transition % -> %', OLD.status, NEW.status;
        END IF;
        IF NEW.status = 'verified' THEN
            NEW.verified_at = now();
        ELSE
            NEW.yanked_at = now();
        END IF;
    ELSIF NEW.verified_at IS DISTINCT FROM OLD.verified_at OR NEW.yanked_at IS DISTINCT FROM OLD.yanked_at THEN
        RAISE EXCEPTION 'content_releases: verified_at/yanked_at are set only by status transitions';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER content_releases_guard BEFORE UPDATE OR DELETE ON content_releases
    FOR EACH ROW EXECUTE FUNCTION content_releases_guard();

CREATE TABLE content_blobs (
    digest text NOT NULL,
    size bigint NOT NULL,
    storage_key text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    last_pinned_at timestamp with time zone,
    gc_marked_at timestamp with time zone,
    CONSTRAINT content_blobs_pkey PRIMARY KEY (digest),
    CONSTRAINT content_blobs_size_check CHECK (size >= 0),
    CONSTRAINT content_blobs_digest_check CHECK (digest ~ '^sha256:[0-9a-f]{64}$')
);
CREATE INDEX idx_content_blobs_gc_marked ON content_blobs USING btree (gc_marked_at) WHERE (gc_marked_at IS NOT NULL);

CREATE FUNCTION content_blobs_guard() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.size IS DISTINCT FROM OLD.size OR NEW.storage_key IS DISTINCT FROM OLD.storage_key THEN
        RAISE EXCEPTION 'content_blobs are immutable: size and storage_key cannot change';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER content_blobs_guard BEFORE UPDATE ON content_blobs
    FOR EACH ROW EXECUTE FUNCTION content_blobs_guard();

-- Blobs are global and content-addressed, so a blob row carries no owner.
-- Ownership flows blob -> content_blob_refs -> release -> course -> org; any
-- dedup/exists lookup on behalf of a tenant MUST go through that join so one
-- org can never learn another org's digests.
CREATE TABLE content_blob_refs (
    release_id uuid NOT NULL,
    digest text NOT NULL,
    CONSTRAINT content_blob_refs_pkey PRIMARY KEY (release_id, digest),
    CONSTRAINT content_blob_refs_release_id_fkey FOREIGN KEY (release_id) REFERENCES content_releases(id) ON DELETE RESTRICT,
    CONSTRAINT content_blob_refs_digest_fkey FOREIGN KEY (digest) REFERENCES content_blobs(digest) ON DELETE RESTRICT
);
CREATE INDEX idx_content_blob_refs_digest ON content_blob_refs USING btree (digest);

-- release_id NULL = the org tracks the latest verified release of the course.
CREATE TABLE org_course_pins (
    org_id uuid NOT NULL,
    course_id uuid NOT NULL,
    release_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT org_course_pins_pkey PRIMARY KEY (org_id, course_id),
    CONSTRAINT org_course_pins_org_id_fkey FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT org_course_pins_course_id_fkey FOREIGN KEY (course_id) REFERENCES courses(id) ON DELETE RESTRICT,
    CONSTRAINT org_course_pins_release_fkey FOREIGN KEY (release_id, course_id) REFERENCES content_releases(id, course_id) ON DELETE RESTRICT
);
CREATE INDEX idx_org_course_pins_course ON org_course_pins USING btree (course_id);
CREATE INDEX idx_org_course_pins_release ON org_course_pins USING btree (release_id) WHERE (release_id IS NOT NULL);
CREATE TRIGGER trg_org_course_pins_updated_at BEFORE UPDATE ON org_course_pins
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

ALTER TABLE courses
    ADD COLUMN source text DEFAULT 'legacy'::text NOT NULL,
    ADD CONSTRAINT courses_source_check CHECK (source = ANY (ARRAY['legacy'::text, 'bundle'::text]));

ALTER TABLE enrollments
    ADD COLUMN release_id uuid,
    ADD CONSTRAINT enrollments_release_fkey FOREIGN KEY (release_id, course_id) REFERENCES content_releases(id, course_id) ON DELETE RESTRICT;
CREATE INDEX idx_enrollments_release ON enrollments USING btree (release_id) WHERE (release_id IS NOT NULL);

ALTER TABLE lab_sessions
    ADD COLUMN release_id uuid,
    ADD CONSTRAINT lab_sessions_release_fkey FOREIGN KEY (release_id) REFERENCES content_releases(id) ON DELETE RESTRICT;
CREATE INDEX idx_lab_sessions_release ON lab_sessions USING btree (release_id) WHERE (release_id IS NOT NULL);

-- Shared by enrollments, lab_sessions and org_course_pins: only verified
-- releases may be pointed at. lab_sessions has no course_id, so its lab's
-- course must equal the release's course (enrollments/pins use the composite FK).
CREATE FUNCTION content_releases_require_verified() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    rel_status text;
    rel_course uuid;
    lab_course uuid;
BEGIN
    IF NEW.release_id IS NULL THEN
        RETURN NEW;
    END IF;
    SELECT status, course_id INTO rel_status, rel_course FROM content_releases WHERE id = NEW.release_id;
    IF rel_status IS DISTINCT FROM 'verified' THEN
        RAISE EXCEPTION '%: release % is not verified', TG_TABLE_NAME, NEW.release_id;
    END IF;
    IF TG_TABLE_NAME = 'lab_sessions' THEN
        SELECT course_id INTO lab_course FROM lab_definitions WHERE id = NEW.lab_id;
        IF lab_course IS DISTINCT FROM rel_course THEN
            RAISE EXCEPTION 'lab_sessions: lab % does not belong to the course of release %', NEW.lab_id, NEW.release_id;
        END IF;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER enrollments_require_verified_release BEFORE INSERT ON enrollments
    FOR EACH ROW EXECUTE FUNCTION content_releases_require_verified();
CREATE TRIGGER enrollments_require_verified_release_upd BEFORE UPDATE OF release_id ON enrollments
    FOR EACH ROW WHEN (NEW.release_id IS DISTINCT FROM OLD.release_id) EXECUTE FUNCTION content_releases_require_verified();
CREATE TRIGGER lab_sessions_require_verified_release BEFORE INSERT ON lab_sessions
    FOR EACH ROW EXECUTE FUNCTION content_releases_require_verified();
CREATE TRIGGER lab_sessions_require_verified_release_upd BEFORE UPDATE OF release_id ON lab_sessions
    FOR EACH ROW WHEN (NEW.release_id IS DISTINCT FROM OLD.release_id) EXECUTE FUNCTION content_releases_require_verified();
CREATE TRIGGER org_course_pins_require_verified_release BEFORE INSERT ON org_course_pins
    FOR EACH ROW EXECUTE FUNCTION content_releases_require_verified();
CREATE TRIGGER org_course_pins_require_verified_release_upd BEFORE UPDATE OF release_id ON org_course_pins
    FOR EACH ROW WHEN (NEW.release_id IS DISTINCT FROM OLD.release_id) EXECUTE FUNCTION content_releases_require_verified();
