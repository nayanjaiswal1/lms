-- A guest's exact progress percent, so the community median is exact instead of a bucket midpoint.
-- NULL for rows written by clients that only send a bucket; the rollup falls back to the midpoint there.
ALTER TABLE presence_learners
    ADD COLUMN percent smallint,
    ADD CONSTRAINT presence_learners_percent_check CHECK (((percent >= 1) AND (percent <= 100)));
