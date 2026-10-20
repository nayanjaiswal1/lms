DROP INDEX IF EXISTS wiki_pages_template_org_idx;
ALTER TABLE wiki_pages DROP CONSTRAINT IF EXISTS wiki_pages_template_org_check;
ALTER TABLE wiki_pages DROP COLUMN IF EXISTS org_id;
