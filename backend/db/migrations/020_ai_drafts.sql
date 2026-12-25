CREATE TABLE public.ai_drafts (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('questions', 'coding', 'outline', 'lab')),
    request jsonb NOT NULL,
    content jsonb NOT NULL,
    previous jsonb,
    warnings jsonb DEFAULT '[]'::jsonb NOT NULL,
    flagged boolean DEFAULT false NOT NULL,
    status text DEFAULT 'review' NOT NULL CHECK (status IN ('review', 'published')),
    result jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);
CREATE INDEX ai_drafts_user_idx ON public.ai_drafts (user_id, org_id, created_at DESC, id DESC);
CREATE INDEX ai_drafts_org_idx ON public.ai_drafts (org_id);
