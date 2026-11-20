DROP TRIGGER IF EXISTS courses_require_verified_release_upd ON courses;
DROP TRIGGER IF EXISTS courses_require_verified_release ON courses;
DROP INDEX IF EXISTS idx_courses_active_release;
ALTER TABLE courses DROP CONSTRAINT IF EXISTS courses_active_release_fkey;
ALTER TABLE courses DROP COLUMN IF EXISTS active_release_id;

-- Restore 037's function body.
CREATE OR REPLACE FUNCTION content_releases_require_verified() RETURNS trigger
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
