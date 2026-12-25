CREATE TABLE public.lesson_videos (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    module_id uuid REFERENCES public.course_modules(id) ON DELETE SET NULL,
    storage_key text NOT NULL UNIQUE,
    content_type text NOT NULL CHECK (content_type IN ('video/mp4', 'video/webm')),
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    duration_seconds integer NOT NULL CHECK (duration_seconds BETWEEN 1 AND 86400),
    state text NOT NULL DEFAULT 'uploading' CHECK (state IN ('uploading', 'ready', 'failed')),
    error_message text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_lesson_videos_org ON public.lesson_videos (org_id);
CREATE INDEX idx_lesson_videos_module ON public.lesson_videos (module_id, created_at DESC);
CREATE INDEX idx_lesson_videos_unready ON public.lesson_videos (updated_at) WHERE state <> 'ready';

CREATE TABLE public.lesson_captions (
    storage_key text NOT NULL REFERENCES public.lesson_videos(storage_key) ON DELETE CASCADE,
    language text NOT NULL CHECK (language ~ '^[a-z]{2,3}(-[A-Za-z0-9]{2,8})?$'),
    label text NOT NULL CHECK (length(label) BETWEEN 1 AND 60),
    body text NOT NULL CHECK (octet_length(body) BETWEEN 1 AND 1048576),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (storage_key, language)
);

CREATE TABLE public.lesson_watch (
    module_id uuid NOT NULL REFERENCES public.course_modules(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    storage_key text NOT NULL,
    watched_seconds integer NOT NULL DEFAULT 0 CHECK (watched_seconds >= 0),
    furthest_seconds integer NOT NULL DEFAULT 0 CHECK (furthest_seconds >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (module_id, storage_key, user_id)
);
CREATE INDEX idx_lesson_watch_user ON public.lesson_watch (user_id);
