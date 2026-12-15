-- migrate-lint: allow-destructive rolls back the columns added in the up migration; fails if a learner already used a coupon twice
DROP INDEX IF EXISTS idx_purchases_coupon_user_open;
CREATE UNIQUE INDEX IF NOT EXISTS ux_course_purchases_coupon_user_open ON purchases (coupon_id, user_id)
    WHERE coupon_id IS NOT NULL AND status IN ('pending', 'completed');

DROP INDEX IF EXISTS idx_coupon_redemptions_coupon_user;
ALTER TABLE coupon_redemptions ADD CONSTRAINT coupon_redemptions_coupon_user_key UNIQUE (coupon_id, user_id);

ALTER TABLE coupons DROP COLUMN IF EXISTS max_per_user, DROP COLUMN IF EXISTS min_purchase_cents;
