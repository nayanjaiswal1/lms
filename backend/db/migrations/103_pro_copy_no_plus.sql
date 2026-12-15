UPDATE pricing_tiers SET features = '["Everything in Free", "40 lab-hours a month, 3 lab sessions at a time", "System design canvas", "Live interview board", "Load-test simulator"]'::jsonb, updated_at = now()
WHERE id = 'individual_pro'
  AND features = '["Everything in Plus", "40 lab-hours a month, 3 lab sessions at a time", "System design canvas", "Live interview board", "Load-test simulator"]'::jsonb;
