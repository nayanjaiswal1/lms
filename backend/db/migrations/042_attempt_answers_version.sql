-- F2: an attempt answer pins the question version it was served, so a later
-- release repointing assessment_questions.version_id never regrades or
-- re-reviews an attempt already in flight.
ALTER TABLE attempt_answers ADD COLUMN version_id uuid;

UPDATE attempt_answers ans SET version_id = aq.version_id
FROM assessment_questions aq WHERE aq.id = ans.assessment_question_id;

-- migrate-lint: allow-destructive column was added and fully backfilled in this same migration, so SET NOT NULL cannot fail
ALTER TABLE attempt_answers
    ALTER COLUMN version_id SET NOT NULL,
    ADD CONSTRAINT attempt_answers_version_id_fkey FOREIGN KEY (version_id) REFERENCES question_versions(id) ON DELETE RESTRICT;
CREATE INDEX idx_attempt_answers_version ON attempt_answers USING btree (version_id);

-- Every insert site leaves version_id unset; the row takes the link's current version.
CREATE FUNCTION attempt_answers_pin_version() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.version_id IS NULL THEN
        SELECT version_id INTO NEW.version_id FROM assessment_questions WHERE id = NEW.assessment_question_id;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER attempt_answers_pin_version BEFORE INSERT ON attempt_answers
    FOR EACH ROW EXECUTE FUNCTION attempt_answers_pin_version();
