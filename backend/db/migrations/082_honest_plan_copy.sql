-- Plan cards listed bullets their plan does not include (Pro's monthly mentor
-- credits and priority lab queue, Growth's mentor booking and Enterprise's audit
-- log, which every organization already has), badged plans nobody can buy as
-- "Most popular", and priced Enterprise as "Contact us". Bullets now follow the
-- plan_limits gates and quotas. Each update only touches a row still holding the
-- copy it was seeded with, so wording edited from /platform/pricing is kept.
UPDATE pricing_tiers SET features = '["Enroll in free courses, no limit", "Coding problems, quizzes, and spaced-repetition flashcards", "3 lab-hours a month, 1 lab session at a time", "Public practice tests — no account needed to try them"]'::jsonb, updated_at = now()
WHERE id = 'individual_free'
  AND features = '["Enroll in free courses, no limit", "Coding problems, quizzes, and spaced-repetition flashcards", "1 lab session at a time", "Public practice tests — no account needed to try them"]'::jsonb;

UPDATE pricing_tiers SET features = '["Everything in Free", "15 lab-hours a month, 2 lab sessions at a time", "Verifiable completion certificates"]'::jsonb, updated_at = now()
WHERE id = 'individual_plus'
  AND features = '["Everything in Free", "Up to 15 lab-hours a month, 2 sessions at once", "AI-generated revision digest and quiz variants", "Verifiable completion certificates", "Multi-sheet problem tracker with overlap view"]'::jsonb;

UPDATE pricing_tiers SET features = '["Everything in Plus", "40 lab-hours a month, 3 lab sessions at a time", "System design canvas", "Live interview board", "Load-test simulator"]'::jsonb, updated_at = now()
WHERE id = 'individual_pro'
  AND features = '["Everything in Plus", "Up to 40 lab-hours a month, priority queue", "System design canvas and live interview board", "AI mock interviews with personalized feedback", "2 mentor session credits every month"]'::jsonb;

UPDATE pricing_tiers SET features = '["Up to 10 members", "Admin, instructor, mentor, and student roles", "Shared course library and wiki", "Batch chat for each cohort", "Mentor session booking", "Audit log for admins"]'::jsonb, updated_at = now()
WHERE id = 'org_starter'
  AND features = '["Up to 10 members", "Admin, instructor, mentor, and student roles", "Shared course library and wiki", "Batch chat for each cohort"]'::jsonb;

UPDATE pricing_tiers SET features = '["Everything in Starter", "Unlimited seats", "Proctored assessments with auto-grading and analytics", "Anonymous public tests for candidate screening", "GitLab integration for graded submissions"]'::jsonb, updated_at = now()
WHERE id = 'org_growth'
  AND features = '["Unlimited seats", "Proctored assessments with auto-grading and analytics", "Anonymous public tests for candidate screening", "Mentor session booking with credit pools", "GitLab integration for graded submissions"]'::jsonb;

UPDATE pricing_tiers SET features = '["Everything in Growth", "SSO and custom domain", "Dedicated support and a custom AI token budget"]'::jsonb, updated_at = now()
WHERE id = 'org_enterprise'
  AND features = '["Everything in Growth", "SSO and custom domain", "Audit log and compliance exports", "Dedicated support and a custom AI token budget"]'::jsonb;

UPDATE pricing_tiers SET price = 'Custom', billing_note = 'priced per program', updated_at = now()
WHERE id = 'org_enterprise' AND price = 'Contact us' AND billing_note = 'custom';

UPDATE pricing_tiers SET highlighted = false, updated_at = now()
WHERE id IN ('individual_pro', 'org_growth') AND highlighted AND cta_disabled;
