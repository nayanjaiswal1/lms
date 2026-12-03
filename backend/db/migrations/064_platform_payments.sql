-- Platform payments console: when a purchase was refunded (revenue by day needs
-- it; updated_at moves on any later touch), how many times a gateway delivered
-- the same event, and the indexes the cross-org purchase search relies on.

ALTER TABLE purchases ADD COLUMN refunded_at timestamptz;
UPDATE purchases SET refunded_at = updated_at WHERE status = 'refunded';

ALTER TABLE payment_events ADD COLUMN delivery_count integer NOT NULL DEFAULT 1;

CREATE INDEX idx_purchases_payment_ref ON purchases (provider, payment_ref) WHERE payment_ref IS NOT NULL;
CREATE INDEX idx_purchases_revenue ON purchases (purchased_at) WHERE status IN ('completed', 'refunding', 'refunded');
CREATE INDEX idx_purchases_refunded_at ON purchases (refunded_at) WHERE refunded_at IS NOT NULL;
CREATE INDEX idx_purchases_listing ON purchases (created_at DESC, id DESC);
CREATE INDEX idx_payment_events_provider_ref ON payment_events (provider, provider_ref) WHERE provider_ref IS NOT NULL;
CREATE INDEX idx_payment_events_purchase ON payment_events (purchase_id) WHERE purchase_id IS NOT NULL;
CREATE INDEX idx_payment_events_problem ON payment_events (received_at DESC, id DESC)
    WHERE processed_at IS NULL OR error IS NOT NULL OR delivery_count > 1;
