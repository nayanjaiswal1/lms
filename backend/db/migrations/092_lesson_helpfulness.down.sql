-- migrate-lint: allow-destructive rolls back lesson helpfulness votes added in the up migration
DROP INDEX IF EXISTS idx_feedback_helpful_module;
DELETE FROM feedback WHERE kind = 'helpful' OR subject_type = 'module';
ALTER TABLE feedback DROP CONSTRAINT feedback_answered_or_skipped;
ALTER TABLE feedback ADD CONSTRAINT feedback_answered_or_skipped CHECK (
    skipped_at IS NOT NULL
    OR (kind = 'rating' AND rating IS NOT NULL)
    OR (kind = 'experience' AND experience IS NOT NULL));
ALTER TABLE feedback DROP CONSTRAINT feedback_subject_type_check;
ALTER TABLE feedback ADD CONSTRAINT feedback_subject_type_check
    CHECK (subject_type IN ('course', 'assessment', 'lab', 'mentor', 'mentor_session'));
ALTER TABLE feedback DROP COLUMN IF EXISTS helpful;
