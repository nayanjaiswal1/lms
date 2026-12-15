-- Timed, ranked coding contests (#345) over the org's existing coding problems.
-- Contest submissions are separate from practice submissions, so a contest never changes
-- course progress or practice XP. contest_results holds the final ranks written once when a
-- contest ends; the Contest Winner badge is granted from it.
CREATE TABLE contests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 200),
    description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 5000),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    scoring text NOT NULL DEFAULT 'icpc' CHECK (scoring IN ('icpc', 'points')),
    freeze_minutes integer NOT NULL DEFAULT 0 CHECK (freeze_minutes >= 0),
    late_join boolean NOT NULL DEFAULT false,
    published_at timestamptz,
    finalized_at timestamptz,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);

CREATE INDEX contests_org_starts_idx ON contests (org_id, starts_at DESC, id DESC);
CREATE INDEX contests_to_finalize_idx ON contests (ends_at) WHERE finalized_at IS NULL AND published_at IS NOT NULL;

CREATE TABLE contest_problems (
    contest_id uuid NOT NULL REFERENCES contests(id) ON DELETE CASCADE,
    problem_id uuid NOT NULL REFERENCES coding_problems(id) ON DELETE CASCADE,
    position integer NOT NULL,
    points integer NOT NULL DEFAULT 100 CHECK (points BETWEEN 1 AND 10000),
    PRIMARY KEY (contest_id, problem_id)
);

CREATE TABLE contest_participants (
    contest_id uuid NOT NULL REFERENCES contests(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    registered_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (contest_id, user_id)
);

CREATE TABLE contest_submissions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    contest_id uuid NOT NULL,
    user_id uuid NOT NULL,
    problem_id uuid NOT NULL,
    language text NOT NULL,
    source_code text NOT NULL,
    status text NOT NULL CHECK (status IN ('accepted', 'wrong_answer', 'runtime_error', 'compile_error', 'tle')),
    tests_passed integer NOT NULL,
    tests_total integer NOT NULL,
    runtime_ms integer NOT NULL,
    created_at timestamptz NOT NULL,
    FOREIGN KEY (contest_id, user_id) REFERENCES contest_participants(contest_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (contest_id, problem_id) REFERENCES contest_problems(contest_id, problem_id) ON DELETE CASCADE
);

CREATE INDEX contest_submissions_board_idx ON contest_submissions (contest_id, user_id, problem_id, created_at);

CREATE TABLE contest_results (
    contest_id uuid NOT NULL REFERENCES contests(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rank integer NOT NULL,
    solved integer NOT NULL,
    score integer NOT NULL,
    penalty_minutes integer NOT NULL,
    PRIMARY KEY (contest_id, user_id)
);

INSERT INTO permissions (code, name, description, module) VALUES
    ('contests.manage', 'Manage Contests', 'Create, schedule and publish coding contests and see the live scoreboard during a freeze', 'contests')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r
CROSS JOIN permissions p
WHERE r.is_system AND r.name IN ('tenant_admin', 'instructor') AND p.code = 'contests.manage'
ON CONFLICT DO NOTHING;

INSERT INTO reward_definitions (slug, name, description, icon, badge_tier, xp_value, trigger_event, trigger_threshold) VALUES
    ('contest_winner', 'Contest Winner', 'Finished first in a coding contest.', '👑', 'gold', 500, 'contest_winner', 1)
ON CONFLICT (slug) DO NOTHING;
