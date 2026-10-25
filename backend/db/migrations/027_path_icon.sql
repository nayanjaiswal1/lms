-- 027_path_icon.sql
-- A path's own icon: a name from the allow-list in internal/paths/icons.go (NULL = the kind's default icon).
-- Group icons live in paths.group_meta (GroupMeta.icon), so they need no column.
ALTER TABLE paths ADD COLUMN icon text CHECK (icon ~ '^[a-z0-9-]{1,40}$');
