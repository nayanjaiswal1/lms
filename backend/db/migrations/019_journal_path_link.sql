-- A journal entry may belong to a learning path (the daily study log of a path); deleting the path keeps the entry.
ALTER TABLE learning_journal_entries ADD COLUMN IF NOT EXISTS path_id uuid REFERENCES paths(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_learning_journal_entries_user_path_date
    ON learning_journal_entries (user_id, path_id, entry_date);
