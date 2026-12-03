DROP INDEX IF EXISTS idx_payment_events_problem;
DROP INDEX IF EXISTS idx_payment_events_purchase;
DROP INDEX IF EXISTS idx_payment_events_provider_ref;
DROP INDEX IF EXISTS idx_purchases_listing;
DROP INDEX IF EXISTS idx_purchases_refunded_at;
DROP INDEX IF EXISTS idx_purchases_revenue;
DROP INDEX IF EXISTS idx_purchases_payment_ref;
ALTER TABLE payment_events DROP COLUMN IF EXISTS delivery_count;
ALTER TABLE purchases DROP COLUMN IF EXISTS refunded_at;
