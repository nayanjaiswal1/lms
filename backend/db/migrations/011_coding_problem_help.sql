CREATE TABLE public.coding_problem_help (
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    problem_id uuid NOT NULL REFERENCES public.coding_problems(id) ON DELETE CASCADE,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    hints_revealed integer DEFAULT 0 NOT NULL CHECK (hints_revealed >= 0),
    gave_up_at timestamp with time zone,
    helped_at timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (user_id, problem_id, org_id)
);

CREATE INDEX coding_problem_help_problem_idx ON public.coding_problem_help (problem_id);
CREATE INDEX coding_problem_help_org_idx ON public.coding_problem_help (org_id);
