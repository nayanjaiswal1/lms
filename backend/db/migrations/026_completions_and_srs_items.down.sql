CREATE TABLE IF NOT EXISTS habit_completions (
    habit_id uuid NOT NULL,
    period_start date NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    count integer DEFAULT 1 NOT NULL,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT habit_completions_count_check CHECK ((count > 0)),
    CONSTRAINT habit_completions_pkey PRIMARY KEY (habit_id, period_start),
    CONSTRAINT habit_completions_habit_id_fkey FOREIGN KEY (habit_id) REFERENCES habits(id) ON DELETE CASCADE
);

ALTER TABLE user_problem_progress
    ADD COLUMN IF NOT EXISTS revision_at timestamp with time zone,
    ADD COLUMN IF NOT EXISTS review_count integer DEFAULT 0 NOT NULL;

CREATE TABLE IF NOT EXISTS user_problem_reviews (
    user_id uuid NOT NULL,
    topic_tag text NOT NULL,
    review_no integer NOT NULL,
    reviewed_at timestamp with time zone NOT NULL,
    CONSTRAINT user_problem_reviews_review_no_check CHECK ((review_no >= 1)),
    CONSTRAINT user_problem_reviews_pkey PRIMARY KEY (user_id, topic_tag, review_no),
    CONSTRAINT user_problem_reviews_user_id_topic_tag_fkey FOREIGN KEY (user_id, topic_tag) REFERENCES user_problem_progress(user_id, topic_tag) ON UPDATE CASCADE ON DELETE CASCADE
);

UPDATE user_problem_progress p SET revision_at = i.due_at
  FROM srs_items i
 WHERE i.subject_type = 'problem' AND i.user_id = p.user_id AND i.subject_id = p.topic_tag;

INSERT INTO user_problem_reviews (user_id, topic_tag, review_no, reviewed_at)
SELECT c.user_id, c.subject_id, c.seq, c.completed_at
  FROM completions c
  JOIN user_problem_progress p ON p.user_id = c.user_id AND p.topic_tag = c.subject_id
 WHERE c.subject_type = 'problem' AND c.seq IS NOT NULL
ON CONFLICT DO NOTHING;

UPDATE user_problem_progress p SET review_count = r.n
  FROM (SELECT user_id, topic_tag, count(*)::int AS n FROM user_problem_reviews GROUP BY user_id, topic_tag) r
 WHERE r.user_id = p.user_id AND r.topic_tag = p.topic_tag;

INSERT INTO habit_completions (habit_id, period_start, created_at, count, metadata)
SELECT c.subject_id::uuid, c.occurred_on, c.completed_at, c.count, c.metadata
  FROM completions c
  JOIN habits h ON h.id = c.subject_id::uuid AND h.user_id = c.user_id
 WHERE c.subject_type = 'habit'
ON CONFLICT DO NOTHING;

-- Problem rows are not cards; cards get their date column back.
DELETE FROM srs_items WHERE subject_type = 'problem';
ALTER TABLE srs_items ADD COLUMN IF NOT EXISTS due_date date DEFAULT CURRENT_DATE NOT NULL;
UPDATE srs_items SET due_date = due_at::date;

CREATE TABLE IF NOT EXISTS srs_reviews (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    card_id uuid NOT NULL,
    user_id uuid NOT NULL,
    quality smallint NOT NULL,
    interval_days integer NOT NULL,
    ease_factor double precision NOT NULL,
    reviewed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT srs_reviews_quality_check CHECK (((quality >= 0) AND (quality <= 3))),
    CONSTRAINT srs_reviews_pkey PRIMARY KEY (id),
    CONSTRAINT srs_reviews_card_id_fkey FOREIGN KEY (card_id) REFERENCES srs_items(id) ON DELETE CASCADE,
    CONSTRAINT srs_reviews_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_srs_reviews_user_reviewed ON srs_reviews USING btree (user_id, reviewed_at DESC);
INSERT INTO srs_reviews (id, card_id, user_id, quality, interval_days, ease_factor, reviewed_at)
SELECT c.id, c.subject_id::uuid, c.user_id, (c.metadata->>'quality')::smallint,
       (c.metadata->>'interval_days')::int, (c.metadata->>'ease_factor')::double precision, c.completed_at
  FROM completions c
  JOIN srs_items i ON i.id = c.subject_id::uuid
 WHERE c.subject_type = 'srs_item'
ON CONFLICT (id) DO NOTHING;

DROP TABLE IF EXISTS completions;

DROP INDEX IF EXISTS idx_srs_items_problem;
DROP INDEX IF EXISTS idx_srs_items_user_due;
ALTER TABLE srs_items
    DROP CONSTRAINT IF EXISTS srs_items_subject_type_check,
    DROP COLUMN IF EXISTS subject_type,
    DROP COLUMN IF EXISTS subject_id,
    DROP COLUMN IF EXISTS due_at,
    ALTER COLUMN front DROP DEFAULT,
    ALTER COLUMN back DROP DEFAULT;

DO $$
DECLARE
    r record;
BEGIN
    IF to_regclass('public.srs_items') IS NOT NULL AND to_regclass('public.srs_cards') IS NULL THEN
        ALTER TABLE srs_items RENAME TO srs_cards;
        FOR r IN SELECT conname FROM pg_constraint
                  WHERE conrelid = 'public.srs_cards'::regclass AND conname LIKE 'srs\_items\_%' LOOP
            EXECUTE format('ALTER TABLE srs_cards RENAME CONSTRAINT %I TO %I',
                           r.conname, replace(r.conname, 'srs_items_', 'srs_cards_'));
        END LOOP;
        ALTER INDEX IF EXISTS idx_srs_items_front_trgm_capture RENAME TO idx_srs_cards_front_trgm_capture;
        ALTER INDEX IF EXISTS idx_srs_items_annotation RENAME TO idx_srs_cards_annotation;
    END IF;
END $$;
CREATE INDEX IF NOT EXISTS idx_srs_cards_user_due ON srs_cards USING btree (user_id, due_date);
