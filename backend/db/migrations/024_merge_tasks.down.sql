-- Reverse of 024: recreate diary_tasks, move kind/source-linked rows back, rename tasks to whatnow_tasks.
DO $$
BEGIN
  IF to_regclass('public.tasks') IS NULL THEN
    RETURN;
  END IF;

  CREATE TABLE diary_tasks (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    title text NOT NULL,
    kind text DEFAULT 'todo'::text NOT NULL,
    tags text[] DEFAULT '{}'::text[] NOT NULL,
    done boolean DEFAULT false NOT NULL,
    source_entry_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    CONSTRAINT diary_tasks_description_len_check CHECK ((char_length(description) <= 2000)),
    CONSTRAINT diary_tasks_kind_check CHECK ((kind = ANY (ARRAY['todo'::text, 'buy'::text]))),
    CONSTRAINT diary_tasks_title_len_check CHECK (((char_length(title) >= 1) AND (char_length(title) <= 300))),
    CONSTRAINT diary_tasks_pkey PRIMARY KEY (id),
    CONSTRAINT diary_tasks_source_entry_fkey FOREIGN KEY (source_entry_id) REFERENCES diary_entries(id) ON DELETE SET NULL,
    CONSTRAINT diary_tasks_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
  );
  CREATE INDEX idx_diary_tasks_tags ON diary_tasks USING gin (tags);
  CREATE INDEX idx_diary_tasks_user_open ON diary_tasks USING btree (user_id, done, created_at DESC);

  -- Diary-originated rows (captured from an entry, or buy items) go back to diary_tasks.
  INSERT INTO diary_tasks (id, user_id, title, kind, tags, done, source_entry_id, created_at, updated_at, description)
  SELECT id, user_id, left(title, 300), kind, tags, status = 'done', source_entry_id, created_at, touched_at, left(COALESCE(body, ''), 2000)
  FROM tasks
  WHERE source_entry_id IS NOT NULL OR kind = 'buy';
  DELETE FROM tasks WHERE source_entry_id IS NOT NULL OR kind = 'buy';

  DROP INDEX idx_tasks_tags;
  DROP INDEX idx_tasks_source_entry;
  ALTER TABLE tasks
    DROP CONSTRAINT tasks_kind_check,
    DROP CONSTRAINT tasks_source_entry_fkey,
    DROP COLUMN kind,
    DROP COLUMN source_entry_id;

  ALTER INDEX idx_tasks_scheduled_start RENAME TO idx_whatnow_tasks_scheduled_start;
  ALTER INDEX idx_tasks_user_status RENAME TO idx_whatnow_tasks_user_status;
  ALTER TABLE tasks RENAME CONSTRAINT tasks_importance_check TO whatnow_tasks_importance_check;
  ALTER TABLE tasks RENAME CONSTRAINT tasks_urgency_check TO whatnow_tasks_urgency_check;
  ALTER TABLE tasks RENAME CONSTRAINT tasks_status_check TO whatnow_tasks_status_check;
  ALTER TABLE tasks RENAME CONSTRAINT tasks_user_id_fkey TO whatnow_tasks_user_id_fkey;
  ALTER TABLE tasks RENAME CONSTRAINT tasks_pkey TO whatnow_tasks_pkey;
  ALTER TABLE tasks RENAME TO whatnow_tasks;

  DELETE FROM role_permissions WHERE permission_id = (SELECT id FROM permissions WHERE code = 'content.tasks');
  DELETE FROM user_permission_overrides WHERE permission_id = (SELECT id FROM permissions WHERE code = 'content.tasks');
  DELETE FROM permissions WHERE code = 'content.tasks';
END
$$;
