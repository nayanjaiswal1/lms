-- migrate-lint: allow-destructive journal rows are copied into concept_sections with the same ids in this transaction before they are deleted from entries; app code switches in the same deploy
-- Deploy note: the backend chart runs migrations in an init container of each new pod, so during a rolling update
-- old pods still read entries.category and will fail until they are replaced. Journal writes from an old pod in that
-- window are lost. Accepted for this release; deploy it outside peak hours, or scale to one replica first.
-- A zero-downtime split (copy now, drop columns next release) was rejected: it needs dual writes in the app.
-- Merge the learning journal into the concept notebook. A journal entry becomes a
-- concept_sections row (kind 'session', source 'journal') keeping its id, so task links,
-- captures and embeddings that point at an entry still resolve. category -> subject,
-- subcategory -> concept_key. entries keeps only diary pages. Guarded so a re-run on an
-- already-merged database is a no-op.
ALTER TABLE concept_sections
    ADD COLUMN IF NOT EXISTS entry_date date,
    ADD COLUMN IF NOT EXISTS path_id uuid REFERENCES paths(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS ai_analysis jsonb,
    ADD COLUMN IF NOT EXISTS analyzed_hash text,
    ADD COLUMN IF NOT EXISTS analyzed_at timestamptz;
ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS source_section_id uuid REFERENCES concept_sections(id) ON DELETE SET NULL;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'entries' AND column_name = 'category') THEN
    RETURN;
  END IF;

  INSERT INTO concept_sections (id, user_id, subject, concept_key, kind, title, body, fingerprint, source,
                                created_at, updated_at, entry_date, path_id, position,
                                ai_analysis, analyzed_hash, analyzed_at)
  SELECT e.id, e.user_id, e.category, e.subcategory, 'session', e.title, e.content,
         'j:' || e.entry_date::text || ':' || e.category || ':' || e.body_fp, 'journal',
         e.created_at, e.updated_at, e.entry_date, e.path_id,
         COALESCE((SELECT max(s.position) + 1 FROM concept_sections s
                    WHERE s.user_id = e.user_id AND s.concept_key = e.subcategory AND s.source <> 'journal'), 0)
           + row_number() OVER (PARTITION BY e.user_id, e.subcategory ORDER BY e.entry_date, e.created_at, e.id) - 1,
         e.ai_analysis, e.analyzed_hash, e.analyzed_at
  FROM entries e
  WHERE e.entry_type = 'journal'
  ON CONFLICT (id) DO NOTHING;

  IF (SELECT count(*) FROM entries WHERE entry_type = 'journal')
     <> (SELECT count(*) FROM concept_sections s JOIN entries e ON e.id = s.id WHERE e.entry_type = 'journal') THEN
    RAISE EXCEPTION 'journal copy into concept_sections is incomplete';
  END IF;

  -- Re-point tasks at the new section row; the old FK would null them when the entry is deleted.
  UPDATE tasks t SET source_section_id = t.source_entry_id, source_entry_id = NULL
   WHERE t.source_entry_id IN (SELECT id FROM concept_sections WHERE source = 'journal');

  ALTER TABLE captures DROP CONSTRAINT IF EXISTS captures_journal_entry_id_fkey;
  ALTER TABLE captures
    ADD CONSTRAINT captures_journal_entry_id_fkey FOREIGN KEY (journal_entry_id) REFERENCES concept_sections(id) ON DELETE SET NULL;

  DELETE FROM entries WHERE entry_type = 'journal';

  DROP INDEX IF EXISTS idx_entries_journal_unique;
  DROP INDEX IF EXISTS idx_entries_title_trgm;
  DROP INDEX IF EXISTS idx_entries_user_category_subcategory;
  DROP INDEX IF EXISTS idx_entries_user_path_date;
  ALTER TABLE entries DROP CONSTRAINT IF EXISTS entries_journal_required_check;
  ALTER TABLE entries DROP CONSTRAINT IF EXISTS entries_type_check;
  ALTER TABLE entries
    DROP COLUMN body_fp,
    DROP COLUMN category,
    DROP COLUMN subcategory,
    DROP COLUMN title,
    DROP COLUMN path_id;
  ALTER TABLE entries ADD CONSTRAINT entries_type_check CHECK (entry_type = 'diary');
END
$$;

CREATE INDEX IF NOT EXISTS idx_concept_sections_journal_date
    ON concept_sections USING btree (user_id, entry_date DESC, created_at DESC) WHERE source = 'journal';
CREATE INDEX IF NOT EXISTS idx_concept_sections_journal_path
    ON concept_sections USING btree (user_id, path_id, entry_date) WHERE source = 'journal';
CREATE INDEX IF NOT EXISTS idx_concept_sections_title_trgm
    ON concept_sections USING gin (title gin_trgm_ops);
