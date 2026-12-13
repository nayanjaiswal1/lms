UPDATE paths
SET description = 'The 150 most important problems curated by NeetCode.', updated_at = now()
WHERE slug = 'neetcode-150' AND is_system;

UPDATE paths
SET description = 'Step-by-step DSA course from basics to advanced, by Striver (takeuforward).', updated_at = now()
WHERE slug = 'striver-a2z' AND is_system;
