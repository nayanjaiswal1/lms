-- Per-query totals for slow-query review (#293). Needs a superuser; a managed database without one skips it
-- and enables the extension from its own console. The server must also preload it (chart postgres.args).
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_available_extensions WHERE name = 'pg_stat_statements')
       AND (SELECT rolsuper FROM pg_roles WHERE rolname = current_user) THEN
        CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
    END IF;
END
$$;
