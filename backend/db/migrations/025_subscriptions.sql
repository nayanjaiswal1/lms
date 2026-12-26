ALTER TABLE public.pricing_tiers
    ADD COLUMN trial_days smallint DEFAULT 0 NOT NULL CHECK (trial_days BETWEEN 0 AND 90);

CREATE TABLE public.subscription_prices (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    tier_id text NOT NULL REFERENCES public.pricing_tiers(id),
    billing_interval text NOT NULL CHECK (billing_interval IN ('month', 'year')),
    currency text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    amount_cents integer NOT NULL CHECK (amount_cents > 0),
    provider text NOT NULL CHECK (provider IN ('stub', 'stripe', 'razorpay')),
    provider_price_ref text NOT NULL CHECK (length(provider_price_ref) BETWEEN 1 AND 200),
    active boolean DEFAULT true NOT NULL,
    created_by uuid REFERENCES public.users(id) ON DELETE SET NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    UNIQUE (provider, provider_price_ref)
);
CREATE UNIQUE INDEX ux_subscription_prices_active
    ON public.subscription_prices (tier_id, billing_interval, currency, provider) WHERE active;

CREATE TABLE public.subscriptions (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    user_id uuid REFERENCES public.users(id) ON DELETE CASCADE,
    org_id uuid REFERENCES public.organizations(id) ON DELETE CASCADE,
    price_id uuid NOT NULL REFERENCES public.subscription_prices(id),
    pending_price_id uuid REFERENCES public.subscription_prices(id),
    provider text NOT NULL CHECK (provider IN ('stub', 'stripe', 'razorpay')),
    provider_ref text,
    customer_ref text,
    status text DEFAULT 'incomplete' NOT NULL
        CHECK (status IN ('incomplete', 'trialing', 'active', 'past_due', 'canceled', 'expired')),
    current_period_start timestamp with time zone,
    current_period_end timestamp with time zone,
    trial_end timestamp with time zone,
    cancel_at_period_end boolean DEFAULT false NOT NULL,
    past_due_since timestamp with time zone,
    paid_since timestamp with time zone,
    ended_at timestamp with time zone,
    granted_tier_id text REFERENCES public.pricing_tiers(id),
    previous_tier_id text REFERENCES public.pricing_tiers(id),
    last_event_at timestamp with time zone,
    last_snapshot_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CHECK (num_nonnulls(user_id, org_id) = 1),
    CHECK ((status = 'past_due') = (past_due_since IS NOT NULL)),
    CHECK ((status IN ('canceled', 'expired')) = (ended_at IS NOT NULL))
);
CREATE UNIQUE INDEX ux_subscriptions_provider_ref ON public.subscriptions (provider, provider_ref);
CREATE UNIQUE INDEX ux_subscriptions_live_user ON public.subscriptions (user_id)
    WHERE status IN ('trialing', 'active', 'past_due');
CREATE UNIQUE INDEX ux_subscriptions_live_org ON public.subscriptions (org_id)
    WHERE status IN ('trialing', 'active', 'past_due');
CREATE INDEX idx_subscriptions_user ON public.subscriptions (user_id, created_at DESC);
CREATE INDEX idx_subscriptions_org ON public.subscriptions (org_id, created_at DESC);
CREATE INDEX idx_subscriptions_open ON public.subscriptions (status, current_period_end)
    WHERE status NOT IN ('canceled', 'expired');

CREATE TABLE public.subscription_payments (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    subscription_id uuid NOT NULL REFERENCES public.subscriptions(id) ON DELETE CASCADE,
    price_id uuid NOT NULL REFERENCES public.subscription_prices(id),
    provider text NOT NULL,
    invoice_ref text NOT NULL,
    payment_ref text,
    amount_cents integer NOT NULL CHECK (amount_cents > 0),
    refunded_cents integer DEFAULT 0 NOT NULL CHECK (refunded_cents BETWEEN 0 AND amount_cents),
    currency text NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    paid_at timestamp with time zone NOT NULL,
    UNIQUE (provider, invoice_ref)
);
CREATE UNIQUE INDEX ux_subscription_payments_payment_ref ON public.subscription_payments (provider, payment_ref);
CREATE INDEX idx_subscription_payments_subscription ON public.subscription_payments (subscription_id);
CREATE INDEX idx_subscription_payments_paid ON public.subscription_payments (paid_at);
