CREATE TABLE IF NOT EXISTS notebook_undo (
  user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  label text NOT NULL,
  concepts text[] NOT NULL,
  snapshot jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
