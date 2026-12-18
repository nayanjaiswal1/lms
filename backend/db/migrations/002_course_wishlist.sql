CREATE TABLE public.course_wishlist (
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    course_id uuid NOT NULL REFERENCES public.courses(id) ON DELETE CASCADE,
    org_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (user_id, course_id)
);

CREATE INDEX course_wishlist_user_created_idx ON public.course_wishlist (user_id, org_id, created_at DESC);
