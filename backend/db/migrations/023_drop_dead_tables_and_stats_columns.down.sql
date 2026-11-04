ALTER TABLE user_stats
    ADD COLUMN IF NOT EXISTS problems_solved integer DEFAULT 0 NOT NULL,
    ADD COLUMN IF NOT EXISTS certificates_earned integer DEFAULT 0 NOT NULL,
    ADD COLUMN IF NOT EXISTS tests_attempted integer DEFAULT 0 NOT NULL,
    ADD COLUMN IF NOT EXISTS tests_passed integer DEFAULT 0 NOT NULL,
    ADD COLUMN IF NOT EXISTS learning_hours numeric(10,2) DEFAULT 0 NOT NULL,
    ADD COLUMN IF NOT EXISTS roadmaps_completed integer DEFAULT 0 NOT NULL;

CREATE TABLE IF NOT EXISTS project_tasks (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    team_id uuid NOT NULL,
    checkpoint_id uuid,
    title text NOT NULL,
    description text,
    assignee_user_id uuid,
    status text DEFAULT 'todo'::text NOT NULL,
    due_at timestamp with time zone,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_tasks_status_check CHECK ((status = ANY (ARRAY['todo'::text, 'in_progress'::text, 'review'::text, 'done'::text]))),
    CONSTRAINT project_tasks_pkey PRIMARY KEY (id),
    CONSTRAINT project_tasks_assignee_user_id_fkey FOREIGN KEY (assignee_user_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT project_tasks_checkpoint_id_fkey FOREIGN KEY (checkpoint_id) REFERENCES project_checkpoints(id) ON DELETE SET NULL,
    CONSTRAINT project_tasks_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT project_tasks_org_id_fkey FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT project_tasks_team_id_fkey FOREIGN KEY (team_id) REFERENCES project_teams(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_project_tasks_team ON project_tasks USING btree (team_id, status);
