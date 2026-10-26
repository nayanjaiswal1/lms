-- interview_prep_rounds.practice_session_id holds a practice session id, which is an assessment_attempts
-- row (practice.Repo.CreateSession: "the attempt is the session"). Pin that with a foreign key; rounds
-- pointing at an attempt that no longer exists lose the dangling id first.
UPDATE interview_prep_rounds r SET practice_session_id = NULL
 WHERE practice_session_id IS NOT NULL
   AND NOT EXISTS (SELECT 1 FROM assessment_attempts a WHERE a.id = r.practice_session_id);

ALTER TABLE interview_prep_rounds
    ADD CONSTRAINT interview_prep_rounds_practice_session_id_fkey
    FOREIGN KEY (practice_session_id) REFERENCES assessment_attempts(id) ON DELETE SET NULL;
