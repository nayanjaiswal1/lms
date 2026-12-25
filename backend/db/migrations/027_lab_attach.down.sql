DELETE FROM public.role_permissions WHERE permission_id IN (SELECT id FROM public.permissions WHERE code = 'labs.attach');
DELETE FROM public.permissions WHERE code = 'labs.attach';
DROP TABLE IF EXISTS public.lab_recordings;
DROP FUNCTION IF EXISTS public.lab_recordings_tombstone();
DROP TABLE IF EXISTS public.lab_recording_tombstones;
DROP TABLE IF EXISTS public.lab_attachments;
