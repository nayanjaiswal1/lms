-- With SIGNUP_MODE=closed, a visitor without an invite asks for access here; a
-- platform admin approves (which queues an ordinary org invite) or declines.
CREATE TABLE access_requests (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    email citext NOT NULL,
    name text NOT NULL,
    reason text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'pending',
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    reviewed_at timestamp with time zone,
    reviewed_by uuid REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT access_requests_status_check CHECK (status IN ('pending', 'approved', 'declined')),
    CONSTRAINT access_requests_name_check CHECK (char_length(name) BETWEEN 2 AND 80),
    CONSTRAINT access_requests_reason_check CHECK (char_length(reason) <= 1000)
);

-- One open request per email: asking again updates it instead of piling up.
CREATE UNIQUE INDEX uq_access_requests_pending_email ON access_requests (email) WHERE status = 'pending';
CREATE INDEX idx_access_requests_status_created ON access_requests (status, created_at DESC);
