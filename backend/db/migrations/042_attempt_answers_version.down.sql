DROP TRIGGER IF EXISTS attempt_answers_pin_version ON attempt_answers;
DROP FUNCTION IF EXISTS attempt_answers_pin_version();
DROP INDEX IF EXISTS idx_attempt_answers_version;
ALTER TABLE attempt_answers DROP CONSTRAINT IF EXISTS attempt_answers_version_id_fkey, DROP COLUMN IF EXISTS version_id;
