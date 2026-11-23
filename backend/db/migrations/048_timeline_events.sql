-- Daily timeline: calendar events carry what the AI and the learner need to see at a glance
-- (an interview, its company and round, and where it stands). Additive and re-runnable:
-- legacy rows get kind 'other' and keep their status; only the status CHECK is widened
-- (scheduled/cancelled stay valid, so old pods keep working during a rolling update).
ALTER TABLE calendar_events
    ADD COLUMN IF NOT EXISTS kind text DEFAULT 'other'::text NOT NULL,
    ADD COLUMN IF NOT EXISTS company text,
    ADD COLUMN IF NOT EXISTS round text;

ALTER TABLE calendar_events DROP CONSTRAINT IF EXISTS calendar_events_kind_check;
ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_kind_check
    CHECK (kind = ANY (ARRAY['interview'::text, 'deadline'::text, 'study'::text, 'other'::text]));
ALTER TABLE calendar_events DROP CONSTRAINT IF EXISTS calendar_events_company_check;
ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_company_check
    CHECK (company IS NULL OR length(company) <= 120);
ALTER TABLE calendar_events DROP CONSTRAINT IF EXISTS calendar_events_round_check;
ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_round_check
    CHECK (round IS NULL OR length(round) <= 120);

ALTER TABLE calendar_events DROP CONSTRAINT IF EXISTS calendar_events_status_check;
ALTER TABLE calendar_events ADD CONSTRAINT calendar_events_status_check
    CHECK (status = ANY (ARRAY['scheduled'::text, 'done'::text, 'passed'::text, 'rejected'::text, 'offer'::text, 'cancelled'::text]));
