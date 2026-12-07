-- Interview question bank: one deduplicated copy of each question per user,
-- every attempt at it, and JD analyses that map a job description onto the bank.
--
-- iq_questions.fp is the normalised-title fingerprint (lowercased, punctuation
-- and spacing collapsed); unique (user_id, fp) is the hard dedupe. Near-duplicates
-- are caught in code with pg_trgm similarity on title.
-- mastery/status are derived from the attempts and stored so the list can
-- filter and sort without aggregating attempts.

CREATE TABLE iq_questions (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id          uuid REFERENCES organizations(id) ON DELETE SET NULL,
    topic           text NOT NULL CHECK (length(topic) BETWEEN 1 AND 80),
    title           text NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
    fp              text NOT NULL,
    answer          text NOT NULL DEFAULT '' CHECK (length(answer) <= 40000),
    takeaways       text[] NOT NULL DEFAULT '{}',
    importance      text NOT NULL DEFAULT 'medium' CHECK (importance IN ('low', 'medium', 'high', 'critical')),
    status          text NOT NULL DEFAULT 'not_attempted'
                    CHECK (status IN ('not_attempted', 'in_progress', 'needs_revision', 'mastered')),
    mastery         smallint NOT NULL DEFAULT 0 CHECK (mastery BETWEEN 0 AND 100),
    attempt_count   integer NOT NULL DEFAULT 0,
    last_attempt_at timestamptz,
    starred         boolean NOT NULL DEFAULT false,
    notes           text NOT NULL DEFAULT '' CHECK (length(notes) <= 20000),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT iq_questions_user_fp_key UNIQUE (user_id, fp)
);

CREATE INDEX iq_questions_user_topic ON iq_questions (user_id, topic);
CREATE INDEX iq_questions_title_trgm ON iq_questions USING gin (title gin_trgm_ops);

CREATE TABLE iq_attempts (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id uuid NOT NULL REFERENCES iq_questions(id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    answer      text NOT NULL CHECK (length(answer) BETWEEN 1 AND 20000),
    code        text CHECK (code IS NULL OR length(code) <= 50000),
    score       smallint NOT NULL CHECK (score BETWEEN 0 AND 100),
    feedback    text NOT NULL DEFAULT '',
    gaps        text[] NOT NULL DEFAULT '{}',
    source      text NOT NULL CHECK (source IN ('app', 'claude', 'claude_code')),
    idem_key    text,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX iq_attempts_question ON iq_attempts (question_id, created_at DESC);
CREATE UNIQUE INDEX iq_attempts_idem ON iq_attempts (user_id, idem_key) WHERE idem_key IS NOT NULL;

CREATE TABLE iq_jd_analyses (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id     uuid REFERENCES organizations(id) ON DELETE SET NULL,
    title      text NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
    company    text NOT NULL DEFAULT '' CHECK (length(company) <= 120),
    jd_text    text NOT NULL CHECK (length(jd_text) <= 10000),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX iq_jd_analyses_user ON iq_jd_analyses (user_id, created_at DESC);

-- kind: matched = already in the bank, created = a new question the JD needed.
CREATE TABLE iq_jd_questions (
    analysis_id uuid NOT NULL REFERENCES iq_jd_analyses(id) ON DELETE CASCADE,
    question_id uuid NOT NULL REFERENCES iq_questions(id) ON DELETE CASCADE,
    kind        text NOT NULL CHECK (kind IN ('matched', 'created')),
    PRIMARY KEY (analysis_id, question_id)
);

CREATE INDEX iq_jd_questions_question ON iq_jd_questions (question_id);
