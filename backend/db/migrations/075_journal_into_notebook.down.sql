-- Reverse of 075: put journal sections back into entries (same ids) and drop the journal columns from concept_sections.
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'entries' AND column_name = 'category') THEN
    RETURN;
  END IF;

  ALTER TABLE entries DROP CONSTRAINT IF EXISTS entries_type_check;
  ALTER TABLE entries
    ADD COLUMN category text NOT NULL DEFAULT '',
    ADD COLUMN subcategory text NOT NULL DEFAULT '',
    ADD COLUMN title text NOT NULL DEFAULT '',
    ADD COLUMN path_id uuid REFERENCES paths(id) ON DELETE SET NULL;

  INSERT INTO entries (id, user_id, entry_type, entry_date, category, subcategory, title, content, path_id, created_at, updated_at,
                       ai_analysis, analyzed_hash, analyzed_at)
  SELECT id, user_id, 'journal', COALESCE(entry_date, created_at::date), left(subject, 60), left(concept_key, 60),
         left(title, 200), left(body, 20000), path_id, created_at, updated_at, ai_analysis, analyzed_hash, analyzed_at
  FROM concept_sections WHERE source = 'journal';

  ALTER TABLE captures DROP CONSTRAINT IF EXISTS captures_journal_entry_id_fkey;
  ALTER TABLE captures
    ADD CONSTRAINT captures_journal_entry_id_fkey FOREIGN KEY (journal_entry_id) REFERENCES entries(id) ON DELETE SET NULL;

  UPDATE tasks SET source_entry_id = source_section_id, source_section_id = NULL
   WHERE source_section_id IN (SELECT id FROM entries);

  DELETE FROM concept_sections WHERE source = 'journal';

  ALTER TABLE entries
    ADD COLUMN body_fp text GENERATED ALWAYS AS (content_fingerprint(title || E'\n' || content)) STORED;
  ALTER TABLE entries
    ADD CONSTRAINT entries_type_check CHECK (entry_type = ANY (ARRAY['journal'::text, 'diary'::text])),
    ADD CONSTRAINT entries_category_len_check CHECK (char_length(category) <= 60),
    ADD CONSTRAINT entries_subcategory_len_check CHECK (char_length(subcategory) <= 60),
    ADD CONSTRAINT entries_title_len_check CHECK (char_length(title) <= 200),
    ADD CONSTRAINT entries_journal_required_check CHECK (
      entry_type <> 'journal'
      OR (char_length(category) >= 1 AND char_length(subcategory) >= 1
          AND char_length(title) >= 1 AND char_length(content) >= 1));
  CREATE UNIQUE INDEX idx_entries_journal_unique ON entries (user_id, entry_date, category, body_fp) WHERE entry_type = 'journal';
  CREATE INDEX idx_entries_title_trgm ON entries USING gin (title gin_trgm_ops);
  CREATE INDEX idx_entries_user_category_subcategory ON entries USING btree (user_id, category, subcategory);
  CREATE INDEX idx_entries_user_path_date ON entries USING btree (user_id, path_id, entry_date);
END
$$;

DROP INDEX IF EXISTS idx_concept_sections_title_trgm;
DROP INDEX IF EXISTS idx_concept_sections_journal_path;
DROP INDEX IF EXISTS idx_concept_sections_journal_date;
ALTER TABLE tasks DROP COLUMN IF EXISTS source_section_id;
ALTER TABLE concept_sections DROP COLUMN IF EXISTS path_id, DROP COLUMN IF EXISTS entry_date,
    DROP COLUMN IF EXISTS ai_analysis, DROP COLUMN IF EXISTS analyzed_hash, DROP COLUMN IF EXISTS analyzed_at;
