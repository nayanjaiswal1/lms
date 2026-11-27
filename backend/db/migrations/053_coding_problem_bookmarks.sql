-- 053: a learner's bookmarked practice problems.

CREATE TABLE IF NOT EXISTS coding_problem_bookmarks (
    user_id uuid NOT NULL,
    problem_id uuid NOT NULL,
    org_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT coding_problem_bookmarks_pkey PRIMARY KEY (user_id, problem_id),
    CONSTRAINT coding_problem_bookmarks_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT coding_problem_bookmarks_problem_id_fkey FOREIGN KEY (problem_id) REFERENCES coding_problems(id) ON DELETE CASCADE,
    CONSTRAINT coding_problem_bookmarks_org_id_fkey FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE
);
