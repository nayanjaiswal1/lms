-- The NeetCode 150 and Striver's A2Z system paths hold fewer problems than their
-- names suggest (145 of NeetCode's 150; a 95-problem selection of the A2Z sheet).
-- The names stay, since learners know the lists by them; the descriptions now
-- state the real count. Items and progress are untouched.
UPDATE paths
SET description = 'NeetCode''s list of the 150 most important interview problems: 145 of them are available here, grouped by pattern.',
    updated_at = now()
WHERE slug = 'neetcode-150' AND is_system;

UPDATE paths
SET description = 'A 95-problem selection from Striver''s A2Z DSA sheet (takeuforward), step by step from basics to advanced.',
    updated_at = now()
WHERE slug = 'striver-a2z' AND is_system;
