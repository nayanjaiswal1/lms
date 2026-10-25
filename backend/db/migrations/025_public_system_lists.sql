-- 025_public_system_lists.sql
-- System lists (striver-a2z, neetcode-150, blind-75, ...) are readable by anyone, so anonymous visitors get
-- the same guest progress, community stats and public MCP as a public roadmap.
UPDATE paths SET is_public = true WHERE kind = 'list' AND is_system AND NOT is_public;
