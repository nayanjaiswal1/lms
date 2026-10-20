-- 011_certificates_user_course_unique.sql
-- One certificate per learner per course. Issuance was check-then-insert, so
-- concurrent requests could create duplicates. Collapse any existing
-- duplicates (keep the earliest issued; ties broken by id), then enforce it.
DELETE FROM certificates c
USING certificates keep
WHERE c.course_id IS NOT NULL
  AND c.user_id = keep.user_id
  AND c.course_id = keep.course_id
  AND (keep.issued_at, keep.id) < (c.issued_at, c.id);

CREATE UNIQUE INDEX uq_certificates_user_course
    ON certificates (user_id, course_id) WHERE course_id IS NOT NULL;
