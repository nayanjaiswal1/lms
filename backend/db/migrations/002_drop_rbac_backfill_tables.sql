-- One-off snapshots left by the removed 008/010 RBAC backfills. Nothing reads
-- them. Fresh databases never had them (001_baseline omits them), so this only
-- cleans existing ones. No down: the snapshot rows are not recoverable.
DROP TABLE IF EXISTS rbac_010_removed_grants, rbac_010_removed_overrides,
    rbac_010_removed_permissions, rbac_backfill_008, rbac_backfill_010;
