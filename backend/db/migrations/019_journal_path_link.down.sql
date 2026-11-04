DROP INDEX IF EXISTS idx_learning_journal_entries_user_path_date;
ALTER TABLE learning_journal_entries DROP COLUMN IF EXISTS path_id;
