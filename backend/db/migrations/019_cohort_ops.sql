CREATE TABLE public.homework (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    group_id uuid NOT NULL,
    title text NOT NULL CHECK (length(btrim(title)) BETWEEN 1 AND 200),
    instructions text DEFAULT '' NOT NULL CHECK (length(instructions) <= 20000),
    kind text DEFAULT 'assignment' NOT NULL CHECK (kind IN ('assignment', 'project')),
    max_points integer DEFAULT 100 NOT NULL CHECK (max_points BETWEEN 1 AND 1000),
    due_at timestamp with time zone NOT NULL,
    allow_late boolean DEFAULT false NOT NULL,
    late_penalty_percent integer DEFAULT 20 NOT NULL CHECK (late_penalty_percent BETWEEN 0 AND 100),
    peer_review_required boolean DEFAULT false NOT NULL,
    min_peer_reviews integer DEFAULT 2 NOT NULL CHECK (min_peer_reviews BETWEEN 1 AND 5),
    peer_allocated_at timestamp with time zone,
    created_by uuid REFERENCES public.users(id) ON DELETE SET NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    FOREIGN KEY (group_id, org_id) REFERENCES public.groups(id, org_id) ON DELETE CASCADE
);
CREATE INDEX homework_group_idx ON public.homework (group_id, due_at DESC, id DESC);
CREATE INDEX homework_org_idx ON public.homework (org_id);
CREATE INDEX homework_created_by_idx ON public.homework (created_by);
CREATE INDEX homework_allocation_idx ON public.homework (due_at) WHERE peer_review_required AND peer_allocated_at IS NULL;

CREATE TABLE public.homework_submissions (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    homework_id uuid NOT NULL REFERENCES public.homework(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    body text DEFAULT '' NOT NULL CHECK (length(body) <= 50000),
    link_url text CHECK (length(link_url) <= 2048),
    submitted_at timestamp with time zone DEFAULT now() NOT NULL,
    is_late boolean DEFAULT false NOT NULL,
    raw_score numeric(6,2) CHECK (raw_score >= 0),
    score numeric(6,2) CHECK (score >= 0),
    feedback text CHECK (length(feedback) <= 10000),
    graded_by uuid REFERENCES public.users(id) ON DELETE SET NULL,
    graded_at timestamp with time zone,
    showcase_requested boolean DEFAULT false NOT NULL,
    showcase_approved boolean DEFAULT false NOT NULL,
    UNIQUE (homework_id, user_id),
    UNIQUE (id, user_id),
    CHECK ((raw_score IS NULL) = (score IS NULL)),
    CHECK (showcase_requested OR NOT showcase_approved)
);
CREATE INDEX homework_submissions_user_idx ON public.homework_submissions (user_id);
CREATE INDEX homework_submissions_graded_by_idx ON public.homework_submissions (graded_by);
CREATE INDEX homework_submissions_showcase_idx ON public.homework_submissions (submitted_at DESC, id DESC) WHERE showcase_approved;

CREATE TABLE public.peer_reviews (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    submission_id uuid NOT NULL,
    author_id uuid NOT NULL,
    reviewer_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    rating integer CHECK (rating BETWEEN 1 AND 5),
    feedback text CHECK (length(feedback) <= 5000),
    is_helpful boolean,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    reviewed_at timestamp with time zone,
    UNIQUE (submission_id, reviewer_id),
    FOREIGN KEY (submission_id, author_id) REFERENCES public.homework_submissions(id, user_id) ON DELETE CASCADE,
    CONSTRAINT peer_reviews_not_self CHECK (reviewer_id <> author_id),
    CHECK ((rating IS NULL) = (reviewed_at IS NULL))
);
CREATE INDEX peer_reviews_reviewer_idx ON public.peer_reviews (reviewer_id);
CREATE INDEX peer_reviews_author_idx ON public.peer_reviews (submission_id, author_id);

CREATE TABLE public.session_attendance (
    session_id uuid NOT NULL REFERENCES public.mentor_sessions(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    joined_at timestamp with time zone,
    left_at timestamp with time zone,
    status text CHECK (status IN ('present', 'late', 'partial', 'absent', 'excused')),
    recorded_by uuid REFERENCES public.users(id) ON DELETE SET NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (session_id, user_id),
    CHECK (left_at IS NULL OR (joined_at IS NOT NULL AND left_at >= joined_at))
);
CREATE INDEX session_attendance_user_idx ON public.session_attendance (user_id);
CREATE INDEX session_attendance_recorded_by_idx ON public.session_attendance (recorded_by);

CREATE TABLE public.group_grading (
    group_id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    assignments integer DEFAULT 40 NOT NULL CHECK (assignments BETWEEN 0 AND 100),
    quizzes integer DEFAULT 20 NOT NULL CHECK (quizzes BETWEEN 0 AND 100),
    attendance integer DEFAULT 10 NOT NULL CHECK (attendance BETWEEN 0 AND 100),
    projects integer DEFAULT 30 NOT NULL CHECK (projects BETWEEN 0 AND 100),
    pass_mark integer DEFAULT 60 NOT NULL CHECK (pass_mark BETWEEN 0 AND 100),
    late_after_minutes integer DEFAULT 10 NOT NULL CHECK (late_after_minutes BETWEEN 0 AND 120),
    min_attended_percent integer DEFAULT 75 NOT NULL CHECK (min_attended_percent BETWEEN 1 AND 100),
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    FOREIGN KEY (group_id, org_id) REFERENCES public.groups(id, org_id) ON DELETE CASCADE,
    CHECK (assignments + quizzes + attendance + projects = 100)
);

CREATE TABLE public.group_admissions (
    group_id uuid PRIMARY KEY,
    org_id uuid NOT NULL,
    is_open boolean DEFAULT false NOT NULL,
    closes_at timestamp with time zone,
    intro text DEFAULT '' NOT NULL CHECK (length(intro) <= 5000),
    questions jsonb DEFAULT '[]'::jsonb NOT NULL,
    pass_threshold integer CHECK (pass_threshold BETWEEN 0 AND 100),
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    FOREIGN KEY (group_id, org_id) REFERENCES public.groups(id, org_id) ON DELETE CASCADE
);
CREATE INDEX group_admissions_open_idx ON public.group_admissions (org_id) WHERE is_open;

CREATE TABLE public.group_applications (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid NOT NULL,
    group_id uuid NOT NULL,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    motivation text NOT NULL CHECK (length(motivation) BETWEEN 50 AND 5000),
    questions jsonb NOT NULL,
    answers jsonb NOT NULL,
    points jsonb DEFAULT '{}'::jsonb NOT NULL,
    score numeric(5,2),
    status text DEFAULT 'pending' NOT NULL CHECK (status IN ('pending', 'accepted', 'waitlisted', 'rejected', 'withdrawn')),
    decision_note text CHECK (length(decision_note) <= 2000),
    reviewed_by uuid REFERENCES public.users(id) ON DELETE SET NULL,
    reviewed_at timestamp with time zone,
    applied_at timestamp with time zone DEFAULT now() NOT NULL,
    UNIQUE (group_id, user_id),
    FOREIGN KEY (group_id, org_id) REFERENCES public.groups(id, org_id) ON DELETE CASCADE,
    CHECK (status <> 'rejected' OR decision_note IS NOT NULL)
);
CREATE INDEX group_applications_user_idx ON public.group_applications (user_id);
CREATE INDEX group_applications_reviewed_by_idx ON public.group_applications (reviewed_by);
CREATE INDEX group_applications_rank_idx ON public.group_applications (group_id, status, score DESC NULLS LAST, applied_at, id);

CREATE TABLE public.session_action_items (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    session_id uuid NOT NULL REFERENCES public.mentor_sessions(id) ON DELETE CASCADE,
    owner_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    description text NOT NULL CHECK (length(btrim(description)) BETWEEN 1 AND 500),
    due_on date,
    status text DEFAULT 'open' NOT NULL CHECK (status IN ('open', 'done', 'dropped')),
    completed_at timestamp with time zone,
    overdue_notified_at timestamp with time zone,
    created_by uuid REFERENCES public.users(id) ON DELETE SET NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK ((status = 'done') = (completed_at IS NOT NULL))
);
CREATE INDEX session_action_items_session_idx ON public.session_action_items (session_id);
CREATE INDEX session_action_items_owner_idx ON public.session_action_items (owner_id, status);
CREATE INDEX session_action_items_created_by_idx ON public.session_action_items (created_by);
CREATE INDEX session_action_items_due_idx ON public.session_action_items (due_on) WHERE status = 'open' AND overdue_notified_at IS NULL;
