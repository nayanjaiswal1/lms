UPDATE public.pricing_tiers
   SET features = replace(features::text, '"Everything in Free"', '"Everything in Plus"')::jsonb
 WHERE id = 'individual_pro';

UPDATE public.lab_catalog_meta SET category = 'performance' WHERE category = 'perf';
UPDATE public.lab_catalog_meta SET category = 'service-calls' WHERE category = 'service-comm';
