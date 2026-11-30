-- An MCP action's arguments: several undo handlers read them to know what the call changed.
ALTER TABLE audit_logs ADD COLUMN args jsonb;
