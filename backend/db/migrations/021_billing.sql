ALTER TABLE public.purchases
    ADD COLUMN tax_cents integer DEFAULT 0 NOT NULL CHECK (tax_cents >= 0),
    ADD COLUMN tax_rate_bp integer DEFAULT 0 NOT NULL CHECK (tax_rate_bp BETWEEN 0 AND 10000),
    ADD COLUMN tax_name text,
    ADD COLUMN billing jsonb;
DROP INDEX public.ux_course_purchases_completed;

ALTER TABLE public.org_settings ADD COLUMN revenue jsonb DEFAULT '{}'::jsonb NOT NULL;

CREATE TABLE public.tax_rates (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    country text NOT NULL CHECK (country ~ '^[A-Z]{2}$'),
    region text CHECK (region ~ '^[A-Z0-9]{1,3}$'),
    name text NOT NULL CHECK (length(name) BETWEEN 1 AND 40),
    rate_bp integer NOT NULL CHECK (rate_bp BETWEEN 0 AND 10000),
    active boolean DEFAULT false NOT NULL,
    valid_from timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);
CREATE INDEX tax_rates_lookup_idx ON public.tax_rates (country, region, valid_from DESC) WHERE active;
INSERT INTO public.tax_rates (country, region, name, rate_bp) VALUES
    ('IN', NULL, 'GST', 1800), ('GB', NULL, 'VAT', 2000), ('DE', NULL, 'VAT', 1900), ('FR', NULL, 'VAT', 2000),
    ('IT', NULL, 'VAT', 2200), ('ES', NULL, 'VAT', 2100), ('NL', NULL, 'VAT', 2100), ('SG', NULL, 'GST', 900),
    ('AU', NULL, 'GST', 1000), ('CA', NULL, 'GST', 500), ('US', 'CA', 'Sales tax', 725), ('US', 'NY', 'Sales tax', 400),
    ('US', 'TX', 'Sales tax', 625), ('US', 'FL', 'Sales tax', 600);

CREATE TABLE public.billing_profiles (
    user_id uuid PRIMARY KEY REFERENCES public.users(id) ON DELETE CASCADE,
    name text NOT NULL,
    address text NOT NULL,
    region text,
    country text NOT NULL CHECK (country ~ '^[A-Z]{2}$'),
    tax_id text,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.invoice_counters (
    kind text NOT NULL,
    year integer NOT NULL,
    last_number integer NOT NULL,
    PRIMARY KEY (kind, year)
);

CREATE TABLE public.invoices (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid REFERENCES public.organizations(id) ON DELETE SET NULL,
    user_id uuid REFERENCES public.users(id) ON DELETE SET NULL,
    purchase_id uuid REFERENCES public.purchases(id) ON DELETE SET NULL,
    invoice_id uuid REFERENCES public.invoices(id) ON DELETE RESTRICT,
    kind text NOT NULL CHECK (kind IN ('invoice', 'credit_note')),
    number text NOT NULL UNIQUE,
    total_cents integer NOT NULL CHECK (total_cents > 0),
    tax_cents integer NOT NULL CHECK (tax_cents >= 0),
    currency text NOT NULL,
    details jsonb NOT NULL,
    issued_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK ((kind = 'credit_note') = (invoice_id IS NOT NULL))
);
CREATE UNIQUE INDEX invoices_purchase_idx ON public.invoices (purchase_id) WHERE kind = 'invoice';
CREATE INDEX invoices_parent_idx ON public.invoices (invoice_id);
CREATE INDEX invoices_purchase_all_idx ON public.invoices (purchase_id);
CREATE INDEX invoices_user_idx ON public.invoices (user_id, issued_at DESC, id DESC);
CREATE INDEX invoices_org_idx ON public.invoices (org_id);

CREATE TABLE public.course_revenue_shares (
    course_id uuid NOT NULL REFERENCES public.courses(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    share_bp integer NOT NULL CHECK (share_bp BETWEEN 1 AND 10000),
    PRIMARY KEY (course_id, user_id)
);
CREATE INDEX course_revenue_shares_user_idx ON public.course_revenue_shares (user_id);

CREATE TABLE public.payouts (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    source text NOT NULL CHECK (source IN ('instructor', 'affiliate')),
    amount_cents integer NOT NULL CHECK (amount_cents > 0),
    currency text NOT NULL,
    period_start timestamp with time zone NOT NULL,
    period_end timestamp with time zone NOT NULL,
    status text DEFAULT 'processing' NOT NULL CHECK (status IN ('processing', 'paid', 'failed')),
    note text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    settled_at timestamp with time zone,
    settled_by uuid REFERENCES public.users(id) ON DELETE SET NULL
);
CREATE INDEX payouts_org_idx ON public.payouts (org_id, created_at DESC, id DESC);
CREATE INDEX payouts_user_idx ON public.payouts (user_id, org_id, created_at DESC, id DESC);
CREATE INDEX payouts_settled_by_idx ON public.payouts (settled_by) WHERE settled_by IS NOT NULL;

CREATE TABLE public.payout_methods (
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    details_enc bytea NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (org_id, user_id)
);
CREATE INDEX payout_methods_user_idx ON public.payout_methods (user_id);

CREATE TABLE public.earnings (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    source text NOT NULL CHECK (source IN ('instructor', 'affiliate')),
    kind text NOT NULL CHECK (kind IN ('sale', 'refund')),
    purchase_id uuid NOT NULL REFERENCES public.purchases(id) ON DELETE CASCADE,
    credit_note_id uuid REFERENCES public.invoices(id) ON DELETE RESTRICT,
    course_id uuid REFERENCES public.courses(id) ON DELETE SET NULL,
    base_cents integer NOT NULL,
    share_bp integer NOT NULL,
    amount_cents integer NOT NULL,
    currency text NOT NULL,
    available_at timestamp with time zone NOT NULL,
    payout_id uuid REFERENCES public.payouts(id) ON DELETE SET NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (CASE kind WHEN 'sale' THEN amount_cents >= 0 AND credit_note_id IS NULL ELSE amount_cents <= 0 AND credit_note_id IS NOT NULL END)
);
CREATE UNIQUE INDEX earnings_once_idx ON public.earnings (purchase_id, user_id, source, kind, credit_note_id) NULLS NOT DISTINCT;
CREATE INDEX earnings_user_idx ON public.earnings (user_id, org_id, source, created_at DESC, id DESC);
CREATE INDEX earnings_unpaid_idx ON public.earnings (org_id, source, user_id, currency, available_at) WHERE payout_id IS NULL;
CREATE INDEX earnings_payout_idx ON public.earnings (payout_id) WHERE payout_id IS NOT NULL;
CREATE INDEX earnings_course_idx ON public.earnings (course_id);
CREATE INDEX earnings_credit_note_idx ON public.earnings (credit_note_id) WHERE credit_note_id IS NOT NULL;

CREATE TABLE public.affiliates (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    code text NOT NULL UNIQUE,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    UNIQUE (org_id, user_id)
);
CREATE INDEX affiliates_user_idx ON public.affiliates (user_id);

CREATE TABLE public.referral_clicks (
    affiliate_id uuid NOT NULL REFERENCES public.affiliates(id) ON DELETE CASCADE,
    day date DEFAULT CURRENT_DATE NOT NULL,
    visitor_hash text NOT NULL,
    PRIMARY KEY (affiliate_id, day, visitor_hash)
);

CREATE TABLE public.referrals (
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    affiliate_id uuid NOT NULL REFERENCES public.affiliates(id) ON DELETE CASCADE,
    is_signup boolean NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (org_id, user_id)
);
CREATE INDEX referrals_affiliate_idx ON public.referrals (affiliate_id);
CREATE INDEX referrals_user_idx ON public.referrals (user_id);

CREATE TABLE public.gifts (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    purchase_id uuid NOT NULL UNIQUE REFERENCES public.purchases(id) ON DELETE CASCADE,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    course_id uuid NOT NULL REFERENCES public.courses(id) ON DELETE CASCADE,
    code text NOT NULL UNIQUE,
    recipient_email text NOT NULL,
    message text DEFAULT '' NOT NULL,
    status text DEFAULT 'pending' NOT NULL CHECK (status IN ('pending', 'active', 'redeemed', 'void')),
    expires_at timestamp with time zone,
    redeemed_by uuid REFERENCES public.users(id) ON DELETE SET NULL,
    redeemed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);
CREATE INDEX gifts_org_idx ON public.gifts (org_id);
CREATE INDEX gifts_course_idx ON public.gifts (course_id);
CREATE INDEX gifts_redeemed_by_idx ON public.gifts (redeemed_by) WHERE redeemed_by IS NOT NULL;
