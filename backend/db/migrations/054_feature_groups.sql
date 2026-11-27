-- Feature groups (preview cohorts). A feature assigned to one or more groups is in preview: only members of
-- those groups have it. Removing it from its last group releases it to everyone. See features.Service.resolve.
CREATE TABLE feature_groups (
    slug        text PRIMARY KEY CHECK (slug ~ '^[a-z][a-z0-9-]{1,31}$'),
    name        text NOT NULL,
    description text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE feature_group_members (
    group_slug text NOT NULL REFERENCES feature_groups(slug) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (group_slug, user_id)
);
CREATE INDEX idx_feature_group_members_user ON feature_group_members (user_id);
CREATE INDEX idx_feature_group_members_page ON feature_group_members (group_slug, created_at DESC, user_id DESC);

CREATE TABLE feature_group_features (
    group_slug  text NOT NULL REFERENCES feature_groups(slug) ON DELETE CASCADE,
    feature_key text NOT NULL,
    PRIMARY KEY (group_slug, feature_key)
);
CREATE INDEX idx_feature_group_features_key ON feature_group_features (feature_key);

-- Cached feature configs (feature_config_versions): membership moves one user, an assignment moves everyone.
CREATE TRIGGER feature_config_feature_group_members AFTER INSERT OR UPDATE OR DELETE ON public.feature_group_members
    FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('user', 'user_id');
CREATE TRIGGER feature_config_feature_group_features AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.feature_group_features
    FOR EACH STATEMENT EXECUTE FUNCTION public.feature_config_bump_global();

INSERT INTO feature_groups (slug, name, description)
VALUES ('dev', 'Developers', 'Features still being built or tested');
INSERT INTO feature_group_features (group_slug, feature_key)
VALUES ('dev', 'captures'), ('dev', 'practice_ai');
-- First member. A no-op where the account does not exist yet; add it later from Platform > Feature groups.
INSERT INTO feature_group_members (group_slug, user_id)
SELECT 'dev', id FROM users WHERE lower(email) = 'jaiswal2062@gmail.com' AND email_verified;
