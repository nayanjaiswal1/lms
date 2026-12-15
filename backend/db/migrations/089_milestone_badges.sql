-- Milestone badges (#344). problem_solved and course_completed reuse the existing counters;
-- early_bird counts lessons finished before 08:00 in the learner's own timezone; speed_demon is
-- granted by practice when an accepted run beats at least 85% of other solvers.
INSERT INTO reward_definitions (slug, name, description, icon, badge_tier, xp_value, trigger_event, trigger_threshold) VALUES
    ('problem_500', 'Problem Master', 'Solved 500 problems.', '🧠', 'gold', 2500, 'problem_solved', 500),
    ('course_10', 'Lifelong Learner', 'Completed 10 courses.', '🏛️', 'gold', 0, 'course_completed', 10),
    ('early_bird', 'Early Bird', 'Finished a lesson before 8 AM.', '🌅', 'bronze', 0, 'early_bird', 1),
    ('speed_demon', 'Speed Demon', 'Solved a problem faster than 85% of other solvers.', '🏎️', 'silver', 0, 'speed_demon', 1)
ON CONFLICT (slug) DO NOTHING;
