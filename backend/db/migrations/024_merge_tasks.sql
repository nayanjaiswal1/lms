-- migrate-lint: allow-destructive data copied into tasks in this transaction before the old table is dropped; app code switches in the same deploy
-- Merge whatnow_tasks and diary_tasks into one generic `tasks` store.
-- Guarded so a re-run on an already-merged database is a no-op.
DO $$
BEGIN
  IF to_regclass('public.whatnow_tasks') IS NULL THEN
    RETURN;
  END IF;

  ALTER TABLE whatnow_tasks RENAME TO tasks;
  ALTER TABLE tasks RENAME CONSTRAINT whatnow_tasks_pkey TO tasks_pkey;
  ALTER TABLE tasks RENAME CONSTRAINT whatnow_tasks_user_id_fkey TO tasks_user_id_fkey;
  ALTER TABLE tasks RENAME CONSTRAINT whatnow_tasks_status_check TO tasks_status_check;
  ALTER TABLE tasks RENAME CONSTRAINT whatnow_tasks_urgency_check TO tasks_urgency_check;
  ALTER TABLE tasks RENAME CONSTRAINT whatnow_tasks_importance_check TO tasks_importance_check;
  ALTER INDEX idx_whatnow_tasks_scheduled_start RENAME TO idx_tasks_scheduled_start;
  ALTER INDEX idx_whatnow_tasks_user_status RENAME TO idx_tasks_user_status;

  ALTER TABLE tasks
    ADD COLUMN kind text NOT NULL DEFAULT 'todo',
    ADD COLUMN source_entry_id uuid,
    ADD CONSTRAINT tasks_kind_check CHECK (kind = ANY (ARRAY['todo'::text, 'buy'::text])),
    ADD CONSTRAINT tasks_source_entry_fkey FOREIGN KEY (source_entry_id) REFERENCES diary_entries(id) ON DELETE SET NULL;
  CREATE INDEX idx_tasks_tags ON tasks USING gin (tags);
  CREATE INDEX idx_tasks_source_entry ON tasks (source_entry_id) WHERE source_entry_id IS NOT NULL;

  IF to_regclass('public.diary_tasks') IS NOT NULL THEN
    INSERT INTO tasks (id, user_id, title, status, kind, tags, body, source_entry_id, created_at, touched_at, completed_at)
    SELECT id, user_id, title,
           CASE WHEN done THEN 'done' ELSE 'inbox' END,
           kind, tags, NULLIF(description, ''), source_entry_id, created_at, updated_at,
           CASE WHEN done THEN updated_at END
    FROM diary_tasks
    ON CONFLICT (id) DO NOTHING;
    DROP TABLE diary_tasks;
  END IF;

  -- One permission replaces the previously ungated /api/whatnow routes and
  -- the content.diary-gated diary task routes: grant it to every role and
  -- user override that held either access path.
  INSERT INTO permissions (code, name, description, module)
  VALUES ('content.tasks', 'Tasks', 'Access the personal task store (What Now?, Plan Day, board, diary checklist)', 'content')
  ON CONFLICT (code) DO NOTHING;

  INSERT INTO role_permissions (role_id, permission_id)
  SELECT DISTINCT rp.role_id, (SELECT id FROM permissions WHERE code = 'content.tasks')
  FROM role_permissions rp
  JOIN permissions p ON p.id = rp.permission_id
  WHERE p.code IN ('content.diary', 'features.what_now')
  ON CONFLICT DO NOTHING;

  INSERT INTO user_permission_overrides (user_id, org_id, permission_id, granted_by)
  SELECT DISTINCT o.user_id, o.org_id, (SELECT id FROM permissions WHERE code = 'content.tasks'), o.granted_by
  FROM user_permission_overrides o
  JOIN permissions p ON p.id = o.permission_id
  WHERE p.code IN ('content.diary', 'features.what_now')
  ON CONFLICT DO NOTHING;
END
$$;
