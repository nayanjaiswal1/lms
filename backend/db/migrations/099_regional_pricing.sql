CREATE TABLE ppp_factors (
    country_code text PRIMARY KEY CHECK (country_code ~ '^[A-Z]{2}$'),
    factor numeric(4,2) NOT NULL CHECK (factor > 0 AND factor <= 1),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);

INSERT INTO ppp_factors (country_code, factor) VALUES
    ('US', 1.00), ('CA', 0.95), ('GB', 0.92), ('AU', 0.90), ('DE', 0.88), ('FR', 0.88), ('JP', 0.85), ('CH', 0.80), ('SE', 0.85), ('NO', 0.75),
    ('BR', 0.50), ('MX', 0.55), ('RU', 0.45), ('CN', 0.60), ('TR', 0.50), ('AR', 0.40), ('ZA', 0.45), ('TH', 0.55), ('MY', 0.60), ('PL', 0.65),
    ('IN', 0.30), ('PK', 0.25), ('BD', 0.20), ('NG', 0.25), ('EG', 0.35), ('ID', 0.40), ('PH', 0.40), ('VN', 0.35), ('KE', 0.30), ('GH', 0.25),
    ('UA', 0.35), ('RO', 0.55), ('BG', 0.50), ('RS', 0.45),
    ('CO', 0.45), ('PE', 0.45), ('CL', 0.60), ('VE', 0.20),
    ('MA', 0.40), ('TN', 0.40), ('ET', 0.15), ('TZ', 0.20),
    ('LK', 0.30), ('NP', 0.20), ('MM', 0.25), ('KH', 0.25)
ON CONFLICT (country_code) DO NOTHING;

ALTER TABLE org_settings ADD COLUMN ppp jsonb NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE courses ADD COLUMN ppp_enabled boolean NOT NULL DEFAULT true;

ALTER TABLE purchases
    ADD COLUMN country text CHECK (country ~ '^[A-Z]{2}$'),
    ADD COLUMN applied_ppp_percent smallint NOT NULL DEFAULT 0 CHECK (applied_ppp_percent BETWEEN 0 AND 100),
    ADD COLUMN original_amount_cents integer CHECK (original_amount_cents >= 0),
    ADD COLUMN discount_type text CHECK (discount_type IN ('coupon', 'ppp')),
    ADD COLUMN failure_reason text;

INSERT INTO permissions (code, name, description, module) VALUES
    ('payments.manage_regional_pricing', 'Manage Regional Pricing', 'Turn on purchasing-power pricing and set per-country discounts', 'payments')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r
CROSS JOIN permissions p
WHERE r.is_system AND r.name = 'tenant_admin' AND p.code = 'payments.manage_regional_pricing'
ON CONFLICT DO NOTHING;
