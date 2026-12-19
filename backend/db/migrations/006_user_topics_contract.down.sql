-- Restores the dropped shapes empty; their data comes back only from the pre-deploy backup.
ALTER TABLE public.learning_questions ADD COLUMN notes text DEFAULT ''::text NOT NULL
    CONSTRAINT learning_questions_notes_check CHECK ((length(notes) <= 20000));
ALTER TABLE public.user_topics ADD COLUMN notes jsonb DEFAULT '{}'::jsonb NOT NULL;
CREATE TABLE public.path_item_acks (
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    path_id uuid NOT NULL REFERENCES public.paths(id) ON DELETE CASCADE,
    topic_tag text NOT NULL,
    acked_at timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (user_id, path_id, topic_tag)
);
CREATE VIEW public.user_problem_progress AS
SELECT user_id, topic_key AS topic_tag, status, solved_at, notes, starred AS is_starred, no_revision
  FROM public.user_topics;
