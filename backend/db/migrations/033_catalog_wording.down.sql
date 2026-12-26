UPDATE public.pricing_tiers
   SET features = replace(features::text, '"Everything in Plus"', '"Everything in Free"')::jsonb
 WHERE id = 'individual_pro';
