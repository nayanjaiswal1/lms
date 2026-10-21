DROP TABLE IF EXISTS lab_abuse_flags;
UPDATE lab_sessions SET end_reason = 'idle_timeout' WHERE end_reason = 'cpu_abuse';
ALTER TABLE lab_sessions DROP CONSTRAINT IF EXISTS lab_sessions_end_reason_check;
ALTER TABLE lab_sessions ADD CONSTRAINT lab_sessions_end_reason_check CHECK (
    end_reason = ANY (ARRAY['time_limit'::text, 'idle_timeout'::text, 'provision_timeout'::text,
                            'provision_failed'::text, 'reset_failed'::text]));
ALTER TABLE lab_sessions DROP COLUMN IF EXISTS cpu_strikes;
