-- 038_paths_category_case.sql
-- Path categories are shown as chips; one seeded path had 'dsa' beside the others' 'DSA'.
UPDATE paths SET category = 'DSA' WHERE category = 'dsa';
