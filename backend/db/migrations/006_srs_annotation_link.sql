-- One revision loop: an srs card links to the learning_annotations row it
-- revises (mistake or highlight) through annotation_id. mistake_entry_id was
-- the same idea for mistakes only, with no FK.
UPDATE srs_cards c
   SET annotation_id = c.mistake_entry_id
 WHERE c.mistake_entry_id IS NOT NULL
   AND c.annotation_id IS NULL
   AND EXISTS (SELECT 1 FROM learning_annotations a WHERE a.id = c.mistake_entry_id);

ALTER TABLE srs_cards DROP COLUMN mistake_entry_id;

ALTER TABLE srs_cards DROP CONSTRAINT srs_cards_annotation_id_fkey;
ALTER TABLE srs_cards
  ADD CONSTRAINT srs_cards_annotation_id_fkey
  FOREIGN KEY (annotation_id) REFERENCES learning_annotations(id) ON DELETE CASCADE;

-- One card per annotation.
CREATE UNIQUE INDEX idx_srs_cards_annotation ON srs_cards (annotation_id) WHERE annotation_id IS NOT NULL;
