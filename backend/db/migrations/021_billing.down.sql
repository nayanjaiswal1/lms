DROP TABLE IF EXISTS public.gifts;
DROP TABLE IF EXISTS public.referrals;
DROP TABLE IF EXISTS public.referral_clicks;
DROP TABLE IF EXISTS public.affiliates;
DROP TABLE IF EXISTS public.earnings;
DROP TABLE IF EXISTS public.payout_methods;
DROP TABLE IF EXISTS public.payouts;
DROP TABLE IF EXISTS public.course_revenue_shares;
DROP TABLE IF EXISTS public.invoices;
DROP TABLE IF EXISTS public.invoice_counters;
DROP TABLE IF EXISTS public.billing_profiles;
DROP TABLE IF EXISTS public.tax_rates;
ALTER TABLE public.org_settings DROP COLUMN IF EXISTS revenue;
ALTER TABLE public.purchases
    DROP COLUMN IF EXISTS tax_cents,
    DROP COLUMN IF EXISTS tax_rate_bp,
    DROP COLUMN IF EXISTS tax_name,
    DROP COLUMN IF EXISTS billing;
CREATE UNIQUE INDEX ux_course_purchases_completed ON public.purchases USING btree (user_id, course_id) WHERE (status = 'completed'::text AND product_type = 'course'::text);
