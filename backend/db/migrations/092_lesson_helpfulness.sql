-- Per-lesson "was this helpful?" thumbs (#289): kind 'helpful' on subject 'module' (a lesson).
ALTER TABLE feedback ADD COLUMN helpful boolean;

ALTER TABLE feedback DROP CONSTRAINT feedback_subject_type_check;
ALTER TABLE feedback ADD CONSTRAINT feedback_subject_type_check
    CHECK (subject_type IN ('course', 'assessment', 'lab', 'mentor', 'mentor_session', 'module'));

ALTER TABLE feedback DROP CONSTRAINT feedback_answered_or_skipped;
ALTER TABLE feedback ADD CONSTRAINT feedback_answered_or_skipped CHECK (
    skipped_at IS NOT NULL
    OR (kind = 'rating' AND rating IS NOT NULL)
    OR (kind = 'experience' AND experience IS NOT NULL)
    OR (kind = 'helpful' AND helpful IS NOT NULL));

CREATE INDEX IF NOT EXISTS idx_feedback_helpful_module ON feedback (subject_id) WHERE kind = 'helpful' AND subject_type = 'module';
