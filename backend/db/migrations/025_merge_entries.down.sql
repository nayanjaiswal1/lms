-- Reverse of 025: recreate diary_entries, move diary rows back, rename entries to learning_journal_entries.
DO $$
BEGIN
  IF to_regclass('public.entries') IS NULL THEN
    RETURN;
  END IF;

  CREATE TABLE diary_entries (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    entry_date date DEFAULT CURRENT_DATE NOT NULL,
    content text DEFAULT ''::text NOT NULL,
    ai_analysis jsonb,
    analyzed_hash text,
    analyzed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT diary_entries_content_len_check CHECK ((char_length(content) <= 20000)),
    CONSTRAINT diary_entries_pkey PRIMARY KEY (id),
    CONSTRAINT diary_entries_user_date_unique UNIQUE (user_id, entry_date),
    CONSTRAINT diary_entries_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
  );
  CREATE INDEX idx_diary_entries_user_date ON diary_entries USING btree (user_id, entry_date DESC);

  INSERT INTO diary_entries (id, user_id, entry_date, content, ai_analysis, analyzed_hash, analyzed_at, created_at, updated_at)
  SELECT id, user_id, entry_date, content, ai_analysis, analyzed_hash, analyzed_at, created_at, updated_at
  FROM entries WHERE entry_type = 'diary';

  -- Tasks only ever pointed at diary entries before the merge.
  ALTER TABLE tasks DROP CONSTRAINT tasks_source_entry_fkey;
  UPDATE tasks SET source_entry_id = NULL
  WHERE source_entry_id IS NOT NULL AND source_entry_id NOT IN (SELECT id FROM diary_entries);
  ALTER TABLE tasks
    ADD CONSTRAINT tasks_source_entry_fkey FOREIGN KEY (source_entry_id) REFERENCES diary_entries(id) ON DELETE SET NULL;

  DELETE FROM entries WHERE entry_type = 'diary';

  DROP INDEX idx_entries_user_diary_day;
  ALTER TABLE entries
    DROP CONSTRAINT entries_journal_required_check,
    DROP CONSTRAINT entries_content_len_check,
    DROP CONSTRAINT entries_title_len_check,
    DROP CONSTRAINT entries_subcategory_len_check,
    DROP CONSTRAINT entries_category_len_check,
    DROP CONSTRAINT entries_type_check,
    DROP COLUMN analyzed_at,
    DROP COLUMN analyzed_hash,
    DROP COLUMN ai_analysis,
    DROP COLUMN entry_type,
    ALTER COLUMN category DROP DEFAULT,
    ALTER COLUMN subcategory DROP DEFAULT,
    ALTER COLUMN title DROP DEFAULT,
    ALTER COLUMN content DROP DEFAULT;

  ALTER TABLE entries RENAME TO learning_journal_entries;
  ALTER TABLE learning_journal_entries RENAME CONSTRAINT entries_pkey TO learning_journal_entries_pkey;
  ALTER TABLE learning_journal_entries RENAME CONSTRAINT entries_user_id_fkey TO learning_journal_entries_user_id_fkey;
  ALTER TABLE learning_journal_entries
    ADD CONSTRAINT learning_journal_entries_category_len_check CHECK (((char_length(category) >= 1) AND (char_length(category) <= 60))),
    ADD CONSTRAINT learning_journal_entries_content_len_check CHECK (((char_length(content) >= 1) AND (char_length(content) <= 20000))),
    ADD CONSTRAINT learning_journal_entries_subcategory_len_check CHECK (((char_length(subcategory) >= 1) AND (char_length(subcategory) <= 60))),
    ADD CONSTRAINT learning_journal_entries_title_len_check CHECK (((char_length(title) >= 1) AND (char_length(title) <= 200)));
  ALTER INDEX idx_entries_title_trgm RENAME TO idx_learning_journal_entries_title_trgm;
  ALTER INDEX idx_entries_user_category_subcategory RENAME TO idx_learning_journal_entries_user_category_subcategory;
  ALTER INDEX idx_entries_user_date RENAME TO idx_learning_journal_entries_user_date;
  ALTER INDEX idx_entries_user_path_date RENAME TO idx_learning_journal_entries_user_path_date;

  INSERT INTO permissions (code, name, description, module) VALUES
    ('content.learning_journal', 'Learning Journal', 'Access the personal learning journal', 'content'),
    ('content.diary', 'Diary', 'Access the personal digital diary', 'content')
  ON CONFLICT (code) DO NOTHING;
  INSERT INTO role_permissions (role_id, permission_id)
  SELECT rp.role_id, p.id FROM role_permissions rp
  CROSS JOIN permissions p
  WHERE rp.permission_id = (SELECT id FROM permissions WHERE code = 'content.entries')
    AND p.code IN ('content.learning_journal', 'content.diary')
  ON CONFLICT DO NOTHING;
  INSERT INTO user_permission_overrides (user_id, org_id, permission_id, granted_by)
  SELECT o.user_id, o.org_id, p.id, o.granted_by FROM user_permission_overrides o
  CROSS JOIN permissions p
  WHERE o.permission_id = (SELECT id FROM permissions WHERE code = 'content.entries')
    AND p.code IN ('content.learning_journal', 'content.diary')
  ON CONFLICT DO NOTHING;
  DELETE FROM role_permissions WHERE permission_id = (SELECT id FROM permissions WHERE code = 'content.entries');
  DELETE FROM user_permission_overrides WHERE permission_id = (SELECT id FROM permissions WHERE code = 'content.entries');
  DELETE FROM permissions WHERE code = 'content.entries';
END
$$;
