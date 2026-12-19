CREATE TABLE public.course_output_questions (
    id uuid PRIMARY KEY,
    course_id uuid NOT NULL REFERENCES public.courses(id) ON DELETE CASCADE,
    org_id uuid NOT NULL,
    stable_key text NOT NULL,
    "position" integer NOT NULL,
    topic text NOT NULL,
    language text NOT NULL,
    difficulty text NOT NULL,
    prompt text NOT NULL,
    code text NOT NULL,
    expected_output text NOT NULL,
    options jsonb NOT NULL,
    explanation text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT course_output_questions_options_array CHECK (jsonb_typeof(options) = 'array'),
    UNIQUE (course_id, stable_key)
);

CREATE INDEX course_output_questions_course_position_idx ON public.course_output_questions (course_id, "position");
