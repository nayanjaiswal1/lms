UPDATE lab_sessions SET end_reason = NULL WHERE end_reason = 'user_ended';
ALTER TABLE lab_sessions DROP CONSTRAINT lab_sessions_end_reason_check;
ALTER TABLE lab_sessions ADD CONSTRAINT lab_sessions_end_reason_check CHECK ((end_reason = ANY (ARRAY['time_limit'::text, 'idle_timeout'::text, 'provision_timeout'::text, 'provision_failed'::text, 'reset_failed'::text, 'cpu_abuse'::text, 'no_capacity'::text])));
