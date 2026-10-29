DROP TABLE platform_audit_logs;
DROP TABLE org_change_requests;
UPDATE users SET platform_role = 'user' WHERE platform_role = 'platform_admin';
ALTER TABLE users DROP CONSTRAINT users_platform_role_check;
ALTER TABLE users ADD CONSTRAINT users_platform_role_check
    CHECK (platform_role = ANY (ARRAY['super_admin'::text, 'user'::text]));
