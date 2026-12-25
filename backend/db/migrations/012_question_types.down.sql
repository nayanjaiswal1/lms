ALTER TABLE public.questions DROP CONSTRAINT IF EXISTS questions_type_check;
ALTER TABLE public.questions ADD CONSTRAINT questions_type_check
    CHECK (type = ANY (ARRAY['mcq'::text, 'coding'::text, 'interview_prep'::text, 'subjective'::text])) NOT VALID;
