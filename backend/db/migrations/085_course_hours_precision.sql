-- migrate-lint: allow-destructive widening numeric(5,1) to numeric(6,2) keeps every value and old pods keep writing one decimal
ALTER TABLE courses ALTER COLUMN estimated_hours TYPE numeric(6,2);
