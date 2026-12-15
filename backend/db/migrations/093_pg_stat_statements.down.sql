-- migrate-lint: allow-destructive drops only the query statistics view added by the up migration
DROP EXTENSION IF EXISTS pg_stat_statements;
