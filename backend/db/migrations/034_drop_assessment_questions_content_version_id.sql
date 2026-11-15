-- assessment_questions.version_id (-> question_versions) is the only question
-- snapshot reference; content_version_id was never written by any code path.
ALTER TABLE assessment_questions DROP COLUMN content_version_id;
