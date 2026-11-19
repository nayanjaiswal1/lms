-- One definition of "same text" for write-time dedupe: case/whitespace-insensitive md5.
-- Tables derive their fingerprint via a generated column, so every write path
-- (API, MCP, jobs) is covered without app-side hashing.
CREATE OR REPLACE FUNCTION content_fingerprint(t text) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE
    AS $f$ SELECT md5(lower(btrim(regexp_replace(t, '\s+', ' ', 'g')))) $f$;

-- Highlights: the same passage in the same source is one highlight. Keep the oldest.
DELETE FROM learning_annotations a
 USING learning_annotations b
 WHERE a.annotation_type = 'highlight' AND b.annotation_type = 'highlight'
   AND a.user_id = b.user_id AND a.source_type = b.source_type
   AND a.source_id IS NOT DISTINCT FROM b.source_id
   AND content_fingerprint(a.text) = content_fingerprint(b.text)
   AND (a.created_at, a.id) > (b.created_at, b.id);

ALTER TABLE learning_annotations
    ADD COLUMN IF NOT EXISTS text_fp text GENERATED ALWAYS AS (content_fingerprint(text)) STORED;
CREATE UNIQUE INDEX IF NOT EXISTS idx_learning_annotations_highlight_unique
    ON learning_annotations (user_id, source_type, COALESCE(source_id, '00000000-0000-0000-0000-000000000000'::uuid), text_fp)
    WHERE annotation_type = 'highlight';

-- Journal entries: same day, category and text is one entry. Keep the oldest.
DELETE FROM entries a
 USING entries b
 WHERE a.entry_type = 'journal' AND b.entry_type = 'journal'
   AND a.user_id = b.user_id AND a.entry_date = b.entry_date AND a.category = b.category
   AND content_fingerprint(a.title || E'\n' || a.content) = content_fingerprint(b.title || E'\n' || b.content)
   AND (a.created_at, a.id) > (b.created_at, b.id);

ALTER TABLE entries
    ADD COLUMN IF NOT EXISTS body_fp text GENERATED ALWAYS AS (content_fingerprint(title || E'\n' || content)) STORED;
CREATE UNIQUE INDEX IF NOT EXISTS idx_entries_journal_unique
    ON entries (user_id, entry_date, category, body_fp)
    WHERE entry_type = 'journal';
