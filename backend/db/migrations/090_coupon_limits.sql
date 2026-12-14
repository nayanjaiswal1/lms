-- A coupon's minimum purchase and how many times one learner may use it. The per-user count moves
-- from two unique indexes (which fixed it at one) to a check under the coupon's row lock.
ALTER TABLE coupons
    ADD COLUMN min_purchase_cents integer NOT NULL DEFAULT 0 CONSTRAINT coupons_min_purchase_check CHECK (min_purchase_cents >= 0),
    ADD COLUMN max_per_user integer NOT NULL DEFAULT 1 CONSTRAINT coupons_max_per_user_check CHECK (max_per_user >= 1);

ALTER TABLE coupon_redemptions DROP CONSTRAINT IF EXISTS coupon_redemptions_coupon_user_key;
CREATE INDEX IF NOT EXISTS idx_coupon_redemptions_coupon_user ON coupon_redemptions (coupon_id, user_id);

DROP INDEX IF EXISTS ux_course_purchases_coupon_user_open;
CREATE INDEX IF NOT EXISTS idx_purchases_coupon_user_open ON purchases (coupon_id, user_id)
    WHERE coupon_id IS NOT NULL AND status IN ('pending', 'completed');
