-- The old CHECK only allows scheduled/cancelled, so the outcome (done/passed/rejected/offer)
-- cannot be kept; the mapping is chosen so no rollback re-fires a reminder or hides history:
--   * a concluded one-off that already started stays visible as 'scheduled' (the reminder
--     sweep only looks at future starts, so it does not fire again);
--   * a concluded event that has not started yet, and any recurring master (its future
--     occurrences would all start reminding), becomes 'cancelled' instead.
UPDATE calendar_events
   SET status = CASE WHEN recurrence_rule IS NULL AND starts_at <= now() THEN 'scheduled' ELSE 'cancelled' END
 WHERE status IN ('done', 'passed', 'rejected', 'offer');
ALTER TABLE calendar_events DROP CONSTRAINT IF EXISTS calendar_events_status_check;
ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_status_check
    CHECK (status = ANY (ARRAY['scheduled'::text, 'cancelled'::text]));
ALTER TABLE calendar_events
    DROP CONSTRAINT IF EXISTS calendar_events_kind_check,
    DROP CONSTRAINT IF EXISTS calendar_events_company_check,
    DROP CONSTRAINT IF EXISTS calendar_events_round_check,
    DROP COLUMN IF EXISTS kind,
    DROP COLUMN IF EXISTS company,
    DROP COLUMN IF EXISTS round;
