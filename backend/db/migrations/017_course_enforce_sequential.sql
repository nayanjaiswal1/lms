-- 017_course_enforce_sequential.sql
-- When true, a learner can open a module (and start its lab) only after every
-- earlier required module in section/position order is complete.
ALTER TABLE courses ADD COLUMN enforce_sequential boolean NOT NULL DEFAULT false;
