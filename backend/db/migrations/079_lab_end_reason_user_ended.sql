-- A learner who ends a lab early is recorded as user_ended so the result page can say so.
-- NOT VALID adds the check without a full-table scan; VALIDATE scans separately under a weaker lock.
-- (db.RunMigrations wraps each file in one transaction, so the ADD lock is held until commit; the table is small.)
ALTER TABLE lab_sessions DROP CONSTRAINT lab_sessions_end_reason_check;
ALTER TABLE lab_sessions ADD CONSTRAINT lab_sessions_end_reason_check CHECK ((end_reason = ANY (ARRAY['time_limit'::text, 'idle_timeout'::text, 'provision_timeout'::text, 'provision_failed'::text, 'reset_failed'::text, 'cpu_abuse'::text, 'no_capacity'::text, 'user_ended'::text]))) NOT VALID;
ALTER TABLE lab_sessions VALIDATE CONSTRAINT lab_sessions_end_reason_check;
