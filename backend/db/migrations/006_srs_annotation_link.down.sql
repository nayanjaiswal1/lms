DROP INDEX IF EXISTS idx_srs_cards_annotation;

ALTER TABLE srs_cards DROP CONSTRAINT srs_cards_annotation_id_fkey;
ALTER TABLE srs_cards
  ADD CONSTRAINT srs_cards_annotation_id_fkey
  FOREIGN KEY (annotation_id) REFERENCES learning_annotations(id);

ALTER TABLE srs_cards ADD COLUMN mistake_entry_id uuid;
UPDATE srs_cards c
   SET mistake_entry_id = c.annotation_id
  FROM learning_annotations a
 WHERE a.id = c.annotation_id AND a.annotation_type = 'mistake';
