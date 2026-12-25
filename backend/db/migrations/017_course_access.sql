ALTER TABLE public.courses
    ADD COLUMN meta_title text CHECK (char_length(meta_title) <= 60),
    ADD COLUMN meta_description text CHECK (char_length(meta_description) <= 160),
    ADD COLUMN meta_keywords text[] DEFAULT '{}'::text[] NOT NULL CHECK (cardinality(meta_keywords) <= 10);

ALTER TABLE public.course_modules
    ADD COLUMN unlock_after_days integer CHECK (unlock_after_days BETWEEN 1 AND 1095),
    ADD COLUMN requires_module_id uuid REFERENCES public.course_modules(id) ON DELETE SET NULL,
    ADD CONSTRAINT course_modules_requires_other CHECK (requires_module_id <> id);
CREATE INDEX course_modules_requires_idx ON public.course_modules (requires_module_id) WHERE requires_module_id IS NOT NULL;

CREATE TABLE public.course_prerequisites (
    course_id uuid NOT NULL REFERENCES public.courses(id) ON DELETE CASCADE,
    requires_course_id uuid NOT NULL REFERENCES public.courses(id) ON DELETE CASCADE,
    PRIMARY KEY (course_id, requires_course_id),
    CHECK (course_id <> requires_course_id)
);
CREATE INDEX course_prerequisites_requires_idx ON public.course_prerequisites (requires_course_id);
