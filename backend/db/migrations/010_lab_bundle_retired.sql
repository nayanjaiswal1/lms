CREATE TABLE IF NOT EXISTS public.lab_bundle_retired (
    key text PRIMARY KEY,
    retired_at timestamp with time zone DEFAULT now() NOT NULL
);
