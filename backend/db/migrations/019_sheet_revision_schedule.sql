-- 019_sheet_revision_schedule.sql
-- Spaced revision becomes an explicit, per-sheet list of step lengths (days after the previous
-- milestone: the solve, then each revision) plus a dated history of every revision, replacing the
-- base interval + growth-scheme formula.

ALTER TABLE user_sheets
    ADD COLUMN revision_intervals integer[]
    CONSTRAINT user_sheets_revision_intervals_check CHECK (
        cardinality(revision_intervals) BETWEEN 1 AND 10
        AND 1 <= ALL (revision_intervals) AND 365 >= ALL (revision_intervals)
    );

-- Carry custom settings over: the first steps the old growth scheme would have produced.
UPDATE user_sheets SET revision_intervals = CASE growth_scheme
        WHEN 'ladder' THEN ARRAY[1, 3, 7, 14, 30, 90]
        WHEN 'linear' THEN ARRAY[LEAST(365, base_revision_days), LEAST(365, 2 * base_revision_days),
                                 LEAST(365, 3 * base_revision_days), LEAST(365, 4 * base_revision_days)]
        ELSE ARRAY[LEAST(365, base_revision_days), LEAST(365, 2 * base_revision_days),
                   LEAST(365, 4 * base_revision_days), LEAST(365, 8 * base_revision_days)]
    END
WHERE base_revision_days IS NOT NULL AND growth_scheme IS NOT NULL;

ALTER TABLE user_sheets DROP COLUMN base_revision_days, DROP COLUMN growth_scheme;

-- One row per revision actually done; review_no 1 is the first revision after solving.
CREATE TABLE user_problem_reviews (
    user_id     uuid        NOT NULL,
    topic_tag   text        NOT NULL,
    review_no   integer     NOT NULL CHECK (review_no >= 1),
    reviewed_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, topic_tag, review_no),
    FOREIGN KEY (user_id, topic_tag) REFERENCES user_problem_progress (user_id, topic_tag) ON DELETE CASCADE
);

-- Revisions counted before dates were recorded get approximate dates (one per day after the solve,
-- never in the future) so review_count and the history agree.
UPDATE user_problem_progress SET review_count = 0 WHERE review_count > 0 AND solved_at IS NULL;

INSERT INTO user_problem_reviews (user_id, topic_tag, review_no, reviewed_at)
SELECT upp.user_id, upp.topic_tag, n, LEAST(now(), upp.solved_at + make_interval(days => n))
FROM user_problem_progress upp
CROSS JOIN LATERAL generate_series(1, upp.review_count) AS n
WHERE upp.review_count > 0;
