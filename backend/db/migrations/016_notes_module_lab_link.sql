-- 016_notes_module_lab_link.sql
-- A notes lesson can launch a lab (course_modules.lab_id) via its [[lab]]
-- marker / Launch Lab card. The old CHECK tied lab_id to type='lab' in both
-- directions; keep only "a lab module must have a lab".
ALTER TABLE course_modules DROP CONSTRAINT lab_module_has_lab;
ALTER TABLE course_modules ADD CONSTRAINT lab_module_has_lab CHECK (type <> 'lab' OR lab_id IS NOT NULL);
