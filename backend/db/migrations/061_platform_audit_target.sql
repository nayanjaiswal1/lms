-- Platform audit rows can target things other than a user (a pricing tier, an
-- org feature flag, a job). target_type/target_id name any target; the viewer
-- filters and pages on them. Existing user-targeted rows are backfilled.
ALTER TABLE platform_audit_logs
    ADD COLUMN target_type text,
    ADD COLUMN target_id   text;

UPDATE platform_audit_logs
   SET target_type = 'user', target_id = target_user_id::text
 WHERE target_user_id IS NOT NULL;

CREATE INDEX idx_platform_audit_logs_created ON platform_audit_logs (created_at DESC, id DESC);
CREATE INDEX idx_platform_audit_logs_actor   ON platform_audit_logs (actor_user_id, created_at DESC, id DESC);
CREATE INDEX idx_platform_audit_logs_action  ON platform_audit_logs (action, created_at DESC, id DESC);
CREATE INDEX idx_platform_audit_logs_target  ON platform_audit_logs (target_type, target_id, created_at DESC, id DESC);
