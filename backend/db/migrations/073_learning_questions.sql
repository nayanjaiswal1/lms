-- Questions in the learning memory. A question is content attached to one knowledge
-- point (user_concept_state): status, level and the revision schedule come from that
-- point, and every attempt here is also written to concept_attempts. Only the text
-- the knowledge tables deliberately do not keep lives here: the question, its model
-- answer, takeaways, and each attempt's answer, code, score and gaps.
--
-- fp is the normalised-title fingerprint; unique (user_id, fp) is the hard dedupe.
-- Near-duplicates are caught in code with pg_trgm similarity on title.

CREATE TABLE learning_questions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id      uuid REFERENCES organizations(id) ON DELETE SET NULL,
    concept_key text NOT NULL,
    point_key   text NOT NULL,
    title       text NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
    fp          text NOT NULL,
    answer      text NOT NULL DEFAULT '' CHECK (length(answer) <= 40000),
    takeaways   text[] NOT NULL DEFAULT '{}',
    importance  text NOT NULL DEFAULT 'medium' CHECK (importance IN ('low', 'medium', 'high', 'critical')),
    starred     boolean NOT NULL DEFAULT false,
    notes       text NOT NULL DEFAULT '' CHECK (length(notes) <= 20000),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT learning_questions_user_fp_key UNIQUE (user_id, fp),
    CONSTRAINT learning_questions_point_fkey FOREIGN KEY (user_id, concept_key, point_key)
        REFERENCES user_concept_state (user_id, concept_key, point_key) ON UPDATE CASCADE
);

CREATE INDEX learning_questions_point ON learning_questions (user_id, concept_key, point_key);
CREATE INDEX learning_questions_title_trgm ON learning_questions USING gin (title gin_trgm_ops);

-- concept_attempt_id is the matching knowledge attempt; source self = the student
-- rated their own answer in the app.
CREATE TABLE learning_question_attempts (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id        uuid NOT NULL REFERENCES learning_questions(id) ON DELETE CASCADE,
    user_id            uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    concept_attempt_id uuid REFERENCES concept_attempts(id) ON DELETE SET NULL,
    answer             text NOT NULL DEFAULT '' CHECK (length(answer) <= 20000),
    code               text CHECK (code IS NULL OR length(code) <= 50000),
    score              smallint NOT NULL CHECK (score BETWEEN 0 AND 100),
    feedback           text NOT NULL DEFAULT '',
    gaps               text[] NOT NULL DEFAULT '{}',
    source             text NOT NULL CHECK (source IN ('app', 'self', 'claude', 'claude_code')),
    idem_key           text,
    created_at         timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX learning_question_attempts_question ON learning_question_attempts (question_id, created_at DESC);
CREATE UNIQUE INDEX learning_question_attempts_idem ON learning_question_attempts (user_id, idem_key) WHERE idem_key IS NOT NULL;

CREATE TABLE learning_jd_analyses (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id     uuid REFERENCES organizations(id) ON DELETE SET NULL,
    title      text NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
    company    text NOT NULL DEFAULT '' CHECK (length(company) <= 120),
    jd_text    text NOT NULL CHECK (length(jd_text) <= 10000),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX learning_jd_analyses_user ON learning_jd_analyses (user_id, created_at DESC);

-- kind: matched = the student already had the question, created = the JD needed a new one.
CREATE TABLE learning_jd_questions (
    analysis_id uuid NOT NULL REFERENCES learning_jd_analyses(id) ON DELETE CASCADE,
    question_id uuid NOT NULL REFERENCES learning_questions(id) ON DELETE CASCADE,
    kind        text NOT NULL CHECK (kind IN ('matched', 'created')),
    PRIMARY KEY (analysis_id, question_id)
);

CREATE INDEX learning_jd_questions_question ON learning_jd_questions (question_id);
