DROP INDEX IF EXISTS idx_entries_journal_unique;
ALTER TABLE entries DROP COLUMN IF EXISTS body_fp;
DROP INDEX IF EXISTS idx_learning_annotations_highlight_unique;
ALTER TABLE learning_annotations DROP COLUMN IF EXISTS text_fp;
DROP FUNCTION IF EXISTS content_fingerprint(text);
