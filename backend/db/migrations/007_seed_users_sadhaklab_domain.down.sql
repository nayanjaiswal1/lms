UPDATE users
   SET email = split_part(email, '@', 1) || '@mindforge.dev'
 WHERE email IN (
         'admin@sadhaklab.in', 'orgadmin@sadhaklab.in', 'instructor@sadhaklab.in',
         'mentor@sadhaklab.in', 'student@sadhaklab.in', 'gitlab-student1@sadhaklab.in',
         'gitlab-student2@sadhaklab.in', 'gitlab-student3@sadhaklab.in');

UPDATE users SET email = 'platform-author@mindforge.invalid' WHERE email = 'platform-author@sadhaklab.in';
