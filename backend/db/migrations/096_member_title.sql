ALTER TABLE org_members ADD COLUMN title text
    CONSTRAINT org_members_title_len CHECK (title IS NULL OR char_length(title) BETWEEN 1 AND 100);
