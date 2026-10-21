DROP INDEX IF EXISTS calendar_event_attendees_event_user_key;
DROP INDEX IF EXISTS calendar_event_attendees_id_key;
ALTER TABLE calendar_event_attendees DROP COLUMN IF EXISTS id;
ALTER TABLE calendar_event_attendees DROP COLUMN IF EXISTS created_at;
