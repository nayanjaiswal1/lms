-- One live platform cron row per handler. Older code could register duplicates,
-- and the dispatcher then picks one of them at random. Keep the newest.
UPDATE jobs SET deleted_at = NOW(), updated_at = NOW()
 WHERE id IN (
   SELECT id FROM (
     SELECT id, row_number() OVER (PARTITION BY handler ORDER BY created_at DESC, id DESC) AS n
       FROM jobs
      WHERE job_type = 'cron' AND org_id IS NULL AND deleted_at IS NULL
   ) d WHERE n > 1
 );
CREATE UNIQUE INDEX ux_jobs_platform_cron ON jobs (handler)
 WHERE job_type = 'cron' AND org_id IS NULL AND deleted_at IS NULL;
