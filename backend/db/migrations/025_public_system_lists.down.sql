-- 025_public_system_lists.down.sql
UPDATE paths SET is_public = false WHERE kind = 'list' AND is_system;
