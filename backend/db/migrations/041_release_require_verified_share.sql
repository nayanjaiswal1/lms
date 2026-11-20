-- F2: read the release row FOR SHARE so a concurrent yank (row UPDATE) either
-- commits first (we then see 'yanked' and refuse) or waits for this insert's
-- transaction, closing the yank-vs-session-start window.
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
    SELECT status, course_id INTO rel_status, rel_course FROM content_releases WHERE id = rid FOR SHARE;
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
