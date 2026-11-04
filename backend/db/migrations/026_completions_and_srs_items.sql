-- migrate-lint: allow-destructive data copied into completions/srs_items in this transaction before the old tables are dropped; app code switches in the same deploy
-- One generic completion log (habit check-ins, problem revisions, SRS card
-- reviews) and one SRS table (cards and problem revision schedules). Replaces
-- habit_completions, user_problem_reviews, srs_reviews, srs_cards and the
-- user_problem_progress.revision_at / review_count columns. The runner applies
-- each migration in one transaction; every step is guarded so a re-run is a no-op.

CREATE TABLE IF NOT EXISTS completions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    subject_type text NOT NULL,
    subject_id text NOT NULL,
    occurred_on date NOT NULL,
    seq integer,
    count integer DEFAULT 1 NOT NULL,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    completed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT completions_pkey PRIMARY KEY (id),
    CONSTRAINT completions_subject_type_check CHECK ((subject_type = ANY (ARRAY['habit'::text, 'problem'::text, 'srs_item'::text]))),
    CONSTRAINT completions_count_check CHECK ((count > 0)),
    CONSTRAINT completions_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_completions_habit ON completions USING btree (user_id, subject_id, occurred_on) WHERE (subject_type = 'habit'::text);
CREATE INDEX IF NOT EXISTS idx_completions_habit_day ON completions USING btree (user_id, occurred_on) WHERE (subject_type = 'habit'::text);
CREATE UNIQUE INDEX IF NOT EXISTS idx_completions_problem ON completions USING btree (user_id, subject_id, seq) WHERE (subject_type = 'problem'::text);
CREATE INDEX IF NOT EXISTS idx_completions_subject ON completions USING btree (user_id, subject_type, subject_id);
CREATE INDEX IF NOT EXISTS idx_completions_srs_recent ON completions USING btree (user_id, completed_at DESC) WHERE (subject_type = 'srs_item'::text);

-- srs_cards becomes srs_items; problem rows are keyed by (user_id, subject_id).
DO $$
DECLARE
    r record;
BEGIN
    IF to_regclass('public.srs_cards') IS NOT NULL AND to_regclass('public.srs_items') IS NULL THEN
        ALTER TABLE srs_cards RENAME TO srs_items;
        FOR r IN SELECT conname FROM pg_constraint
                  WHERE conrelid = 'public.srs_items'::regclass AND conname LIKE 'srs\_cards\_%' LOOP
            EXECUTE format('ALTER TABLE srs_items RENAME CONSTRAINT %I TO %I',
                           r.conname, replace(r.conname, 'srs_cards_', 'srs_items_'));
        END LOOP;
        ALTER INDEX IF EXISTS idx_srs_cards_front_trgm_capture RENAME TO idx_srs_items_front_trgm_capture;
        ALTER INDEX IF EXISTS idx_srs_cards_annotation RENAME TO idx_srs_items_annotation;
        ALTER INDEX IF EXISTS idx_srs_cards_user_due RENAME TO idx_srs_items_user_due;
    END IF;
END $$;

ALTER TABLE srs_items
    ADD COLUMN IF NOT EXISTS subject_type text DEFAULT 'card'::text NOT NULL,
    ADD COLUMN IF NOT EXISTS subject_id text,
    ADD COLUMN IF NOT EXISTS due_at timestamp with time zone,
    ALTER COLUMN front SET DEFAULT ''::text,
    ALTER COLUMN back SET DEFAULT ''::text;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_schema = 'public' AND table_name = 'srs_items' AND column_name = 'due_date') THEN
        UPDATE srs_items SET due_at = due_date::timestamp with time zone WHERE due_at IS NULL;
        DROP INDEX IF EXISTS idx_srs_items_user_due;
        ALTER TABLE srs_items DROP COLUMN due_date;
    END IF;
END $$;

ALTER TABLE srs_items
    ALTER COLUMN due_at SET DEFAULT now(),
    ALTER COLUMN due_at SET NOT NULL;
ALTER TABLE srs_items DROP CONSTRAINT IF EXISTS srs_items_subject_type_check;
ALTER TABLE srs_items ADD CONSTRAINT srs_items_subject_type_check CHECK ((subject_type = ANY (ARRAY['card'::text, 'problem'::text])));
CREATE INDEX IF NOT EXISTS idx_srs_items_user_due ON srs_items USING btree (user_id, due_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_srs_items_problem ON srs_items USING btree (user_id, subject_id) WHERE (subject_type = 'problem'::text);

-- Problem revision dates move out of user_problem_progress into srs_items.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
                WHERE table_schema = 'public' AND table_name = 'user_problem_progress' AND column_name = 'revision_at') THEN
        INSERT INTO srs_items (user_id, subject_type, subject_id, source_type, due_at)
        SELECT user_id, 'problem', topic_tag, 'problem', revision_at
          FROM user_problem_progress
         WHERE revision_at IS NOT NULL
        ON CONFLICT (user_id, subject_id) WHERE subject_type = 'problem' DO NOTHING;
    END IF;
END $$;
ALTER TABLE user_problem_progress
    DROP COLUMN IF EXISTS revision_at,
    DROP COLUMN IF EXISTS review_count;

-- Completion log backfill, then drop the three old stores.
DO $$
BEGIN
    IF to_regclass('public.habit_completions') IS NOT NULL THEN
        INSERT INTO completions (user_id, subject_type, subject_id, occurred_on, count, metadata, completed_at)
        SELECT h.user_id, 'habit', hc.habit_id::text, hc.period_start, hc.count, hc.metadata, hc.created_at
          FROM habit_completions hc
          JOIN habits h ON h.id = hc.habit_id
        ON CONFLICT (user_id, subject_id, occurred_on) WHERE subject_type = 'habit' DO NOTHING;
    END IF;
    IF to_regclass('public.user_problem_reviews') IS NOT NULL THEN
        INSERT INTO completions (user_id, subject_type, subject_id, occurred_on, seq, completed_at)
        SELECT user_id, 'problem', topic_tag, reviewed_at::date, review_no, reviewed_at
          FROM user_problem_reviews
        ON CONFLICT (user_id, subject_id, seq) WHERE subject_type = 'problem' DO NOTHING;
    END IF;
    IF to_regclass('public.srs_reviews') IS NOT NULL THEN
        INSERT INTO completions (id, user_id, subject_type, subject_id, occurred_on, metadata, completed_at)
        SELECT id, user_id, 'srs_item', card_id::text, reviewed_at::date,
               jsonb_build_object('quality', quality, 'interval_days', interval_days, 'ease_factor', ease_factor),
               reviewed_at
          FROM srs_reviews
        ON CONFLICT (id) DO NOTHING;
    END IF;
END $$;
DROP TABLE IF EXISTS habit_completions;
DROP TABLE IF EXISTS user_problem_reviews;
DROP TABLE IF EXISTS srs_reviews;
