-- Concept notebook: sections get a manual order and an edit timestamp, so the
-- page can be reordered and edited by hand. Existing rows keep their creation order.
ALTER TABLE concept_sections
    ADD COLUMN IF NOT EXISTS position integer DEFAULT 0 NOT NULL,
    ADD COLUMN IF NOT EXISTS updated_at timestamp with time zone DEFAULT now() NOT NULL;
UPDATE concept_sections s SET position = o.n
  FROM (SELECT id, row_number() OVER (PARTITION BY user_id, concept_key ORDER BY created_at, id) - 1 AS n FROM concept_sections) o
 WHERE s.id = o.id AND s.position <> o.n;
CREATE INDEX IF NOT EXISTS idx_concept_sections_order ON concept_sections USING btree (user_id, concept_key, position);
