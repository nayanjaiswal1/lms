-- A learner's lab that could not be scheduled (no free CPU) ends as no_capacity, not provision_failed:
-- it is a capacity condition, not a broken lab, so it must not trip the repeated-failure alert.
ALTER TABLE lab_sessions DROP CONSTRAINT lab_sessions_end_reason_check;
ALTER TABLE lab_sessions ADD CONSTRAINT lab_sessions_end_reason_check CHECK ((end_reason = ANY (ARRAY['time_limit'::text, 'idle_timeout'::text, 'provision_timeout'::text, 'provision_failed'::text, 'reset_failed'::text, 'cpu_abuse'::text, 'no_capacity'::text])));
