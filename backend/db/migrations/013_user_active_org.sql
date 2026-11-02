-- The org a user last switched to, so a refresh or new login restores it
-- instead of resetting to the default org. NULL means "use the default org".
ALTER TABLE users
    ADD COLUMN active_org_id uuid REFERENCES organizations(id) ON DELETE SET NULL;
