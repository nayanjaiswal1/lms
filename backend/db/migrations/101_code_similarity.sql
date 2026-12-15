CREATE TABLE code_fingerprints (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    question_id uuid NOT NULL,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    practice_submission_id uuid UNIQUE REFERENCES coding_problem_submissions(id) ON DELETE CASCADE,
    contest_submission_id uuid UNIQUE REFERENCES contest_submissions(id) ON DELETE CASCADE,
    coding_submission_id uuid UNIQUE REFERENCES coding_submissions(id) ON DELETE CASCADE,
    shingles bigint[] NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT code_fingerprints_one_source CHECK (num_nonnulls(practice_submission_id, contest_submission_id, coding_submission_id) = 1)
);

CREATE INDEX code_fingerprints_question_idx ON code_fingerprints (org_id, question_id, created_at DESC);

CREATE TABLE similarity_flags (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    fingerprint_id uuid NOT NULL UNIQUE REFERENCES code_fingerprints(id) ON DELETE CASCADE,
    matched_fingerprint_ids uuid[] NOT NULL,
    score real NOT NULL CHECK (score > 0 AND score <= 1),
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'dismissed', 'confirmed')),
    reviewed_by uuid REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE VIEW code_fingerprint_details AS
SELECT fp.id, fp.org_id, fp.user_id, u.name AS user_name, fp.shingles, fp.created_at,
       CASE WHEN fp.practice_submission_id IS NOT NULL THEN 'practice'
            WHEN fp.contest_submission_id IS NOT NULL THEN 'contest'
            ELSE 'assessment' END AS source,
       COALESCE(cp.title, q.title, '') AS question_title,
       COALESCE(co.title, ct.title, a.title, '') AS context_title,
       COALESCE(ps.language, cs.language, sub.language) AS language,
       COALESCE(ps.source_code, cs.source_code, sub.source_code) AS source_code
  FROM code_fingerprints fp
  JOIN users u ON u.id = fp.user_id
  LEFT JOIN coding_problem_submissions ps ON ps.id = fp.practice_submission_id
  LEFT JOIN contest_submissions cs ON cs.id = fp.contest_submission_id
  LEFT JOIN coding_submissions sub ON sub.id = fp.coding_submission_id
  LEFT JOIN coding_problems cp ON cp.id = COALESCE(ps.problem_id, cs.problem_id)
  LEFT JOIN course_modules cm ON cm.id = cp.module_id
  LEFT JOIN courses co ON co.id = cm.course_id AND ps.id IS NOT NULL
  LEFT JOIN contests ct ON ct.id = cs.contest_id
  LEFT JOIN attempt_answers aa ON aa.id = sub.attempt_answer_id
  LEFT JOIN questions q ON q.id = aa.question_id
  LEFT JOIN assessment_attempts att ON att.id = aa.attempt_id
  LEFT JOIN assessments a ON a.id = att.assessment_id;

CREATE INDEX similarity_flags_org_status_idx ON similarity_flags (org_id, status, created_at DESC, id DESC);

INSERT INTO permissions (code, name, description, module) VALUES
    ('integrity.review', 'Review Code Similarity', 'See and resolve code-similarity flags on accepted practice, contest and assessment answers', 'integrity')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r
CROSS JOIN permissions p
WHERE r.is_system AND r.name IN ('tenant_admin', 'instructor') AND p.code = 'integrity.review'
ON CONFLICT DO NOTHING;
