-- 014_lab_abuse_guard.sql
-- lab.monitor_resources kills hosted lab containers that sit at high CPU with
-- no student activity (crypto-miner / runaway-process guard). cpu_strikes counts
-- consecutive over-threshold ticks per session; lab_abuse_flags is the audit
-- row the platform admin page reads.
ALTER TABLE lab_sessions ADD COLUMN cpu_strikes smallint DEFAULT 0 NOT NULL;

ALTER TABLE lab_sessions DROP CONSTRAINT lab_sessions_end_reason_check;
ALTER TABLE lab_sessions ADD CONSTRAINT lab_sessions_end_reason_check CHECK (
    end_reason = ANY (ARRAY['time_limit'::text, 'idle_timeout'::text, 'provision_timeout'::text,
                            'provision_failed'::text, 'reset_failed'::text, 'cpu_abuse'::text]));

CREATE TABLE lab_abuse_flags (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    session_id uuid NOT NULL REFERENCES lab_sessions(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id uuid NOT NULL,
    reason text NOT NULL CHECK (reason IN ('cpu_abuse')),
    cpu_pct numeric(6,1) NOT NULL,
    detected_at timestamptz DEFAULT now() NOT NULL,
    CONSTRAINT lab_abuse_flags_session_reason_key UNIQUE (session_id, reason)
);
CREATE INDEX lab_abuse_flags_detected_at_idx ON lab_abuse_flags (detected_at DESC);
