CREATE TABLE public.daily_recommendations (
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    day date NOT NULL,
    items jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (user_id, org_id, day)
);
CREATE INDEX daily_recommendations_org_idx ON public.daily_recommendations (org_id);

CREATE TABLE public.placement_attempts (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    path_id uuid NOT NULL REFERENCES public.paths(id) ON DELETE CASCADE,
    questions jsonb NOT NULL,
    topics jsonb DEFAULT '[]'::jsonb NOT NULL,
    percentage numeric(5,2),
    level text CHECK (level IN ('beginner', 'intermediate', 'advanced', 'expert')),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    submitted_at timestamp with time zone,
    CHECK ((submitted_at IS NULL) = (level IS NULL))
);
CREATE UNIQUE INDEX placement_attempts_open_idx ON public.placement_attempts (user_id, path_id) WHERE submitted_at IS NULL;
CREATE INDEX placement_attempts_user_idx ON public.placement_attempts (user_id, path_id, submitted_at DESC);
CREATE INDEX placement_attempts_path_idx ON public.placement_attempts (path_id);
CREATE INDEX placement_attempts_org_idx ON public.placement_attempts (org_id);

ALTER TABLE public.user_paths ADD COLUMN adaptive boolean DEFAULT true NOT NULL;
ALTER TABLE public.org_settings ADD COLUMN placement jsonb DEFAULT '{}'::jsonb NOT NULL;
