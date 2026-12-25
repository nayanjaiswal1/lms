CREATE TABLE public.experiments (
    key text PRIMARY KEY,
    status text NOT NULL DEFAULT 'running' CHECK (status IN ('running', 'stopped')),
    started_at timestamptz NOT NULL DEFAULT now(),
    stopped_at timestamptz,
    CHECK ((status = 'stopped') = (stopped_at IS NOT NULL))
);

CREATE TABLE public.experiment_exposures (
    experiment_key text NOT NULL REFERENCES public.experiments(key) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    variant text NOT NULL,
    exposed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (experiment_key, user_id)
);
CREATE INDEX idx_experiment_exposures_user ON public.experiment_exposures (user_id);
