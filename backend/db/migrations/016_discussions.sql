CREATE TABLE public.discussion_threads (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    course_id uuid NOT NULL REFERENCES public.courses(id) ON DELETE CASCADE,
    module_id uuid REFERENCES public.course_modules(id) ON DELETE CASCADE,
    author_id uuid REFERENCES public.users(id) ON DELETE SET NULL,
    title text NOT NULL CHECK (char_length(title) BETWEEN 5 AND 200),
    body text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 10000),
    tags text[] DEFAULT '{}' NOT NULL CHECK (cardinality(tags) <= 5),
    is_pinned boolean DEFAULT false NOT NULL,
    is_locked boolean DEFAULT false NOT NULL,
    accepted_reply_id uuid,
    last_activity_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone
);
CREATE INDEX discussion_threads_course_idx ON public.discussion_threads (course_id, last_activity_at DESC, id DESC) WHERE deleted_at IS NULL;
CREATE INDEX discussion_threads_module_idx ON public.discussion_threads (module_id) WHERE deleted_at IS NULL;
CREATE INDEX discussion_threads_org_idx ON public.discussion_threads (org_id);
CREATE INDEX discussion_threads_author_idx ON public.discussion_threads (author_id);

CREATE TABLE public.discussion_replies (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    thread_id uuid NOT NULL REFERENCES public.discussion_threads(id) ON DELETE CASCADE,
    author_id uuid REFERENCES public.users(id) ON DELETE SET NULL,
    body text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 10000),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone
);
CREATE INDEX discussion_replies_thread_idx ON public.discussion_replies (thread_id, created_at DESC, id DESC);
CREATE INDEX discussion_replies_author_idx ON public.discussion_replies (author_id);

ALTER TABLE public.discussion_threads ADD CONSTRAINT discussion_threads_accepted_fkey
    FOREIGN KEY (accepted_reply_id) REFERENCES public.discussion_replies(id) ON DELETE SET NULL;
CREATE INDEX discussion_threads_accepted_idx ON public.discussion_threads (accepted_reply_id);

CREATE TABLE public.discussion_votes (
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    target_id uuid NOT NULL,
    value smallint NOT NULL CHECK (value IN (-1, 1)),
    PRIMARY KEY (user_id, target_id)
);
CREATE INDEX discussion_votes_target_idx ON public.discussion_votes (target_id);

CREATE TABLE public.discussion_subscriptions (
    thread_id uuid NOT NULL REFERENCES public.discussion_threads(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    PRIMARY KEY (thread_id, user_id)
);
CREATE INDEX discussion_subscriptions_user_idx ON public.discussion_subscriptions (user_id);
