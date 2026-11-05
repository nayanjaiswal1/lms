-- Author-written revision document per course (TipTap JSON: text, images, tables, PDF attachments), shown to enrolled learners.
CREATE TABLE course_revision_content (
    course_id  uuid PRIMARY KEY REFERENCES courses(id) ON DELETE CASCADE,
    org_id     uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    content    jsonb NOT NULL,
    updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT course_revision_content_object CHECK (jsonb_typeof(content) = 'object')
);
