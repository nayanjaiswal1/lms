-- Target skill levels per goal. Data, not code: org_id NULL rows are the
-- platform defaults; an org that defines any row for a goal replaces the
-- defaults for that goal. target_level: 1 beginner .. 4 expert.
CREATE TABLE skill_targets (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid REFERENCES organizations(id) ON DELETE CASCADE,
    goal text NOT NULL CHECK (goal ~ '^[a-z0-9_]{1,64}$'),
    skill text NOT NULL CHECK (skill = lower(skill) AND length(skill) BETWEEN 1 AND 100),
    target_level smallint NOT NULL CHECK (target_level BETWEEN 1 AND 4),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX skill_targets_unique ON skill_targets (COALESCE(org_id, '00000000-0000-0000-0000-000000000000'::uuid), goal, skill);

INSERT INTO skill_targets (goal, skill, target_level) VALUES
    ('web_development', 'html/css', 3),
    ('web_development', 'javascript', 3),
    ('web_development', 'react', 3),
    ('web_development', 'node.js', 2),
    ('web_development', 'typescript', 2),
    ('web_development', 'system design', 2),
    ('data_science', 'python', 3),
    ('data_science', 'statistics', 3),
    ('data_science', 'pandas', 3),
    ('data_science', 'machine learning', 2);
