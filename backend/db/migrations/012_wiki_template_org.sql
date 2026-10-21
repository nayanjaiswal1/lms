-- 012_wiki_template_org.sql
-- Wiki templates (wiki_pages rows with is_template = true and no space) had no
-- tenant column, so every org could list and instantiate every other org's
-- templates. Add org_id and scope all template queries by it.
--
-- Backfill: a template is assigned to its creator's organization only when the
-- creator belongs to exactly one org (unambiguous). Templates whose owner
-- cannot be derived keep org_id NULL and are invisible to every tenant (all
-- template queries filter org_id = caller org); an operator can reassign them
-- with a manual UPDATE.
ALTER TABLE wiki_pages ADD COLUMN org_id uuid REFERENCES organizations(id) ON DELETE CASCADE;

UPDATE wiki_pages p
SET org_id = m.org_id
FROM (
    SELECT user_id, min(org_id::text)::uuid AS org_id
    FROM org_members
    GROUP BY user_id
    HAVING count(DISTINCT org_id) = 1
) m
WHERE p.is_template = true AND p.space_id IS NULL AND p.org_id IS NULL AND m.user_id = p.created_by;

ALTER TABLE wiki_pages ADD CONSTRAINT wiki_pages_template_org_check
    CHECK (NOT (is_template AND space_id IS NULL) OR org_id IS NOT NULL) NOT VALID;

CREATE INDEX wiki_pages_template_org_idx ON wiki_pages (org_id) WHERE is_template = true AND space_id IS NULL;
