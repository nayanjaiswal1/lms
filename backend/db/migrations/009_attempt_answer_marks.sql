ALTER TABLE public.attempt_answers ADD COLUMN IF NOT EXISTS marked_for_review boolean DEFAULT false NOT NULL;
