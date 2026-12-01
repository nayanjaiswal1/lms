-- 052: LeetCode-style practice modules (course_modules.type = "coding").
-- Separate from assessments: no attempts, no timer, unlimited submissions.
-- content mirrors the coding runner input (prompt, languages, starter_code,
-- test_cases); hidden cases stay server-side. A problem dropped from its bundle
-- is retired, never deleted, so submission history survives a republish.

ALTER TABLE course_modules DROP CONSTRAINT IF EXISTS course_modules_type_check;
ALTER TABLE course_modules ADD CONSTRAINT course_modules_type_check
    CHECK (type = ANY (ARRAY['video'::text, 'pdf'::text, 'notes'::text, 'assessment'::text, 'lab'::text, 'system_design'::text, 'coding'::text]));

CREATE TABLE IF NOT EXISTS coding_problems (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    module_id uuid NOT NULL,
    position integer NOT NULL,
    title text NOT NULL,
    difficulty text NOT NULL,
    content jsonb NOT NULL,
    retired_at timestamp with time zone,
    CONSTRAINT coding_problems_pkey PRIMARY KEY (id),
    CONSTRAINT coding_problems_module_id_fkey FOREIGN KEY (module_id) REFERENCES course_modules(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS coding_problems_module_idx ON coding_problems (module_id, position);

CREATE TABLE IF NOT EXISTS coding_problem_submissions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    problem_id uuid NOT NULL,
    language text NOT NULL,
    source_code text NOT NULL,
    status text NOT NULL,
    tests_passed integer NOT NULL,
    tests_total integer NOT NULL,
    runtime_ms integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT coding_problem_submissions_pkey PRIMARY KEY (id),
    CONSTRAINT coding_problem_submissions_org_id_fkey FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT coding_problem_submissions_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT coding_problem_submissions_problem_id_fkey FOREIGN KEY (problem_id) REFERENCES coding_problems(id) ON DELETE CASCADE,
    CONSTRAINT coding_problem_submissions_status_check CHECK (status = ANY (ARRAY['accepted'::text, 'wrong_answer'::text, 'runtime_error'::text, 'compile_error'::text, 'tle'::text]))
);

CREATE INDEX IF NOT EXISTS coding_problem_submissions_user_problem_idx
    ON coding_problem_submissions (user_id, problem_id, created_at DESC);
