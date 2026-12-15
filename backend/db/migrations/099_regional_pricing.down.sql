-- migrate-lint: allow-destructive removes regional pricing added in 099; purchases keep their charged amounts
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code = 'payments.manage_regional_pricing');
DELETE FROM permissions WHERE code = 'payments.manage_regional_pricing';
ALTER TABLE purchases
    DROP COLUMN IF EXISTS failure_reason,
    DROP COLUMN IF EXISTS discount_type,
    DROP COLUMN IF EXISTS original_amount_cents,
    DROP COLUMN IF EXISTS applied_ppp_percent,
    DROP COLUMN IF EXISTS country;
ALTER TABLE courses DROP COLUMN IF EXISTS ppp_enabled;
ALTER TABLE org_settings DROP COLUMN IF EXISTS ppp;
DROP TABLE IF EXISTS ppp_factors;
