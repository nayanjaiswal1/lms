-- migrate-lint: allow-destructive removes the course geo rules table added by the up migration
DROP TABLE IF EXISTS course_geo_rules;
