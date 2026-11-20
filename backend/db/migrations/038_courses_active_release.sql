-- Content pipeline M5b: the DB holds one materialised release per bundle
-- course; courses.active_release_id records which. NULL = nothing activated
-- yet (legacy courses, or a hidden stub awaiting its first verified release).

ALTER TABLE courses
    ADD COLUMN active_release_id uuid,
    ADD CONSTRAINT courses_active_release_fkey FOREIGN KEY (active_release_id, id) REFERENCES content_releases(id, course_id) ON DELETE RESTRICT;
CREATE INDEX idx_courses_active_release ON courses USING btree (active_release_id) WHERE (active_release_id IS NOT NULL);

-- Extend 037's verified-only guard to read the release id from whichever
-- column the table uses (courses.active_release_id vs *.release_id).
CREATE OR REPLACE FUNCTION content_releases_require_verified() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    rid uuid;
    rel_status text;
    rel_course uuid;
    lab_course uuid;
BEGIN
    IF TG_TABLE_NAME = 'courses' THEN
        rid := NEW.active_release_id;
    ELSE
        rid := NEW.release_id;
    END IF;
    IF rid IS NULL THEN
        RETURN NEW;
    END IF;
    SELECT status, course_id INTO rel_status, rel_course FROM content_releases WHERE id = rid;
    IF rel_status IS DISTINCT FROM 'verified' THEN
        RAISE EXCEPTION '%: release % is not verified', TG_TABLE_NAME, rid;
    END IF;
    IF TG_TABLE_NAME = 'lab_sessions' THEN
        SELECT course_id INTO lab_course FROM lab_definitions WHERE id = NEW.lab_id;
        IF lab_course IS DISTINCT FROM rel_course THEN
            RAISE EXCEPTION 'lab_sessions: lab % does not belong to the course of release %', NEW.lab_id, rid;
        END IF;
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER courses_require_verified_release BEFORE INSERT ON courses
    FOR EACH ROW EXECUTE FUNCTION content_releases_require_verified();
CREATE TRIGGER courses_require_verified_release_upd BEFORE UPDATE OF active_release_id ON courses
    FOR EACH ROW WHEN (NEW.active_release_id IS DISTINCT FROM OLD.active_release_id) EXECUTE FUNCTION content_releases_require_verified();
