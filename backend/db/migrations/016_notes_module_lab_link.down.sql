-- 016_notes_module_lab_link.down.sql
UPDATE course_modules SET lab_id = NULL WHERE type <> 'lab';
ALTER TABLE course_modules DROP CONSTRAINT lab_module_has_lab;
ALTER TABLE course_modules ADD CONSTRAINT lab_module_has_lab CHECK ((type = 'lab') = (lab_id IS NOT NULL));
