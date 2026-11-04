-- migrate-lint: allow-destructive data copied into entries in this transaction before the old tables are dropped; app code switches in the same deploy
-- Merge learning_journal_entries and diary_entries into one generic `entries` store.
-- entry_type separates the kinds: 'journal' (many titled entries per day) and
-- 'diary' (one free-form page per day). Ids are preserved. Guarded so a re-run
-- on an already-merged database is a no-op.
DO $$
BEGIN
  IF to_regclass('public.diary_entries') IS NULL THEN
    RETURN;
  END IF;

  ALTER TABLE learning_journal_entries RENAME TO entries;
  ALTER TABLE entries RENAME CONSTRAINT learning_journal_entries_pkey TO entries_pkey;
  ALTER TABLE entries RENAME CONSTRAINT learning_journal_entries_user_id_fkey TO entries_user_id_fkey;
  ALTER TABLE entries DROP CONSTRAINT learning_journal_entries_category_len_check;
  ALTER TABLE entries DROP CONSTRAINT learning_journal_entries_subcategory_len_check;
  ALTER TABLE entries DROP CONSTRAINT learning_journal_entries_title_len_check;
  ALTER TABLE entries DROP CONSTRAINT learning_journal_entries_content_len_check;
  ALTER INDEX idx_learning_journal_entries_title_trgm RENAME TO idx_entries_title_trgm;
  ALTER INDEX idx_learning_journal_entries_user_category_subcategory RENAME TO idx_entries_user_category_subcategory;
  ALTER INDEX idx_learning_journal_entries_user_date RENAME TO idx_entries_user_date;
  ALTER INDEX idx_learning_journal_entries_user_path_date RENAME TO idx_entries_user_path_date;

  ALTER TABLE entries
    ADD COLUMN entry_type text NOT NULL DEFAULT 'journal',
    ADD COLUMN ai_analysis jsonb,
    ADD COLUMN analyzed_hash text,
    ADD COLUMN analyzed_at timestamp with time zone;
  ALTER TABLE entries ALTER COLUMN entry_type DROP DEFAULT;
  ALTER TABLE entries
    ALTER COLUMN category SET DEFAULT '',
    ALTER COLUMN subcategory SET DEFAULT '',
    ALTER COLUMN title SET DEFAULT '',
    ALTER COLUMN content SET DEFAULT '';

  INSERT INTO entries (id, user_id, entry_type, entry_date, category, subcategory, title, content,
                       ai_analysis, analyzed_hash, analyzed_at, created_at, updated_at)
  SELECT id, user_id, 'diary', entry_date, '', '', '', content,
         ai_analysis, analyzed_hash, analyzed_at, created_at, updated_at
  FROM diary_entries;

  ALTER TABLE entries
    ADD CONSTRAINT entries_type_check CHECK (entry_type = ANY (ARRAY['journal'::text, 'diary'::text])),
    ADD CONSTRAINT entries_category_len_check CHECK (char_length(category) <= 60),
    ADD CONSTRAINT entries_subcategory_len_check CHECK (char_length(subcategory) <= 60),
    ADD CONSTRAINT entries_title_len_check CHECK (char_length(title) <= 200),
    ADD CONSTRAINT entries_content_len_check CHECK (char_length(content) <= 20000),
    ADD CONSTRAINT entries_journal_required_check CHECK (
      entry_type <> 'journal'
      OR (char_length(category) >= 1 AND char_length(subcategory) >= 1
          AND char_length(title) >= 1 AND char_length(content) >= 1));
  CREATE UNIQUE INDEX idx_entries_user_diary_day ON entries (user_id, entry_date) WHERE entry_type = 'diary';

  -- Repoint foreign keys, then drop the replaced table.
  ALTER TABLE tasks DROP CONSTRAINT tasks_source_entry_fkey;
  ALTER TABLE tasks
    ADD CONSTRAINT tasks_source_entry_fkey FOREIGN KEY (source_entry_id) REFERENCES entries(id) ON DELETE SET NULL;
  DROP TABLE diary_entries;

  -- One permission replaces content.learning_journal and content.diary.
  INSERT INTO permissions (code, name, description, module)
  VALUES ('content.entries', 'Entries', 'Access the personal learning journal and diary', 'content')
  ON CONFLICT (code) DO NOTHING;

  INSERT INTO role_permissions (role_id, permission_id)
  SELECT DISTINCT rp.role_id, (SELECT id FROM permissions WHERE code = 'content.entries')
  FROM role_permissions rp
  JOIN permissions p ON p.id = rp.permission_id
  WHERE p.code IN ('content.learning_journal', 'content.diary')
  ON CONFLICT DO NOTHING;

  INSERT INTO user_permission_overrides (user_id, org_id, permission_id, granted_by)
  SELECT DISTINCT o.user_id, o.org_id, (SELECT id FROM permissions WHERE code = 'content.entries'), o.granted_by
  FROM user_permission_overrides o
  JOIN permissions p ON p.id = o.permission_id
  WHERE p.code IN ('content.learning_journal', 'content.diary')
  ON CONFLICT DO NOTHING;

  DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code IN ('content.learning_journal', 'content.diary'));
  DELETE FROM user_permission_overrides WHERE permission_id IN (SELECT id FROM permissions WHERE code IN ('content.learning_journal', 'content.diary'));
  DELETE FROM permissions WHERE code IN ('content.learning_journal', 'content.diary');
END
$$;
