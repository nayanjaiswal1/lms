DROP TABLE IF EXISTS coding_problem_submissions;
DROP TABLE IF EXISTS coding_problems;

UPDATE course_modules SET type = 'notes' WHERE type = 'coding';
ALTER TABLE course_modules DROP CONSTRAINT IF EXISTS course_modules_type_check;
ALTER TABLE course_modules ADD CONSTRAINT course_modules_type_check
    CHECK (type = ANY (ARRAY['video'::text, 'pdf'::text, 'notes'::text, 'assessment'::text, 'lab'::text, 'system_design'::text]));
