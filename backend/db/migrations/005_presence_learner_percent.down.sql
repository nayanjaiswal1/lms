ALTER TABLE presence_learners DROP CONSTRAINT IF EXISTS presence_learners_percent_check;
ALTER TABLE presence_learners DROP COLUMN IF EXISTS percent;
