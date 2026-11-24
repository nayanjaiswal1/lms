DROP INDEX IF EXISTS idx_concept_sections_order;
ALTER TABLE concept_sections DROP COLUMN IF EXISTS updated_at, DROP COLUMN IF EXISTS position;
