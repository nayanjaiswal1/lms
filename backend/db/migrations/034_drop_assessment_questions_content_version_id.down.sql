ALTER TABLE assessment_questions ADD COLUMN content_version_id uuid REFERENCES content_versions(id);
