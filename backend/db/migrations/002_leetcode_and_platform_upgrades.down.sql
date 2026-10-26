-- ── 007_path_dismissed_notices ──
ALTER TABLE user_path_preferences DROP CONSTRAINT IF EXISTS user_path_preferences_dismissed_notices_check;
ALTER TABLE user_path_preferences DROP COLUMN IF EXISTS dismissed_notices;

-- ── 005_presence_learner_percent ──
ALTER TABLE presence_learners DROP CONSTRAINT IF EXISTS presence_learners_percent_check;
ALTER TABLE presence_learners DROP COLUMN IF EXISTS percent;

-- ── 004_interview_prep_rounds_session_fk ──
ALTER TABLE interview_prep_rounds DROP CONSTRAINT IF EXISTS interview_prep_rounds_practice_session_id_fkey;

-- ── 003_feature_config_versions ──
DROP TRIGGER IF EXISTS feature_config_permissions ON public.permissions;
DROP TRIGGER IF EXISTS feature_config_pricing_tiers ON public.pricing_tiers;
DROP TRIGGER IF EXISTS feature_config_plan_limits ON public.plan_limits;
DROP TRIGGER IF EXISTS feature_config_organizations_tier ON public.organizations;
DROP TRIGGER IF EXISTS feature_config_org_settings ON public.org_settings;
DROP TRIGGER IF EXISTS feature_config_org_feature_flags ON public.org_feature_flags;
DROP TRIGGER IF EXISTS feature_config_users_tier ON public.users;
DROP TRIGGER IF EXISTS feature_config_user_feature_flags ON public.user_feature_flags;
DROP TRIGGER IF EXISTS feature_config_user_permission_overrides ON public.user_permission_overrides;
DROP FUNCTION IF EXISTS public.feature_config_bump_global();
DROP FUNCTION IF EXISTS public.feature_config_bump_row();
DROP FUNCTION IF EXISTS public.bump_feature_config_version(text, uuid);
DROP TABLE IF EXISTS feature_config_versions;

-- ── 002_leetcode_accounts ──
DROP TABLE IF EXISTS leetcode_accounts;
