-- 019_sheet_revision_schedule.down.sql
ALTER TABLE user_sheets
    ADD COLUMN base_revision_days integer,
    ADD COLUMN growth_scheme text;

UPDATE user_sheets SET base_revision_days = revision_intervals[1], growth_scheme = 'doubling'
WHERE revision_intervals IS NOT NULL;

ALTER TABLE user_sheets DROP COLUMN revision_intervals;
DROP TABLE user_problem_reviews;
