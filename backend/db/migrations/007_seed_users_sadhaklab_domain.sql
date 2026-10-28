-- Seeded accounts move from domains nobody can receive mail on (mindforge.dev,
-- mindforge.invalid) to sadhaklab.in, whose mail is forwarded to the owner's inbox.
-- The seeds insert ON CONFLICT (email), so existing rows must be renamed first or
-- the new address would clash with the old row's primary key. Skips any address
-- already taken.
UPDATE users u
   SET email = split_part(u.email, '@', 1) || '@sadhaklab.in'
 WHERE u.email IN (
         'admin@mindforge.dev', 'orgadmin@mindforge.dev', 'instructor@mindforge.dev',
         'mentor@mindforge.dev', 'student@mindforge.dev', 'gitlab-student1@mindforge.dev',
         'gitlab-student2@mindforge.dev', 'gitlab-student3@mindforge.dev',
         'platform-author@mindforge.invalid')
   AND NOT EXISTS (
         SELECT 1 FROM users o WHERE o.email = split_part(u.email, '@', 1) || '@sadhaklab.in');
