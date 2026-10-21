-- 013_calendar_attendee_id.sql
-- External calendar invites reference the pending attendee row by id and
-- order pending invites by created_at, and
-- upsert accepted attendees with ON CONFLICT (event_id, user_id), but the
-- table had neither an id column nor a matching unique index, so inviting and
-- accepting failed at the first statement. Add both.
ALTER TABLE calendar_event_attendees ADD COLUMN id uuid DEFAULT gen_random_uuid() NOT NULL;
ALTER TABLE calendar_event_attendees ADD COLUMN created_at timestamptz DEFAULT now() NOT NULL;
CREATE UNIQUE INDEX calendar_event_attendees_id_key ON calendar_event_attendees (id);

-- Collapse duplicate (event, user) rows (keep one arbitrary survivor) so the
-- unique index can be created.
DELETE FROM calendar_event_attendees a
USING calendar_event_attendees b
WHERE a.user_id IS NOT NULL
  AND a.event_id = b.event_id AND a.user_id = b.user_id
  AND a.id > b.id;

CREATE UNIQUE INDEX calendar_event_attendees_event_user_key ON calendar_event_attendees (event_id, user_id);
