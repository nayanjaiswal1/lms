-- migrate-lint: allow-destructive rolls back the badge definitions added in the up migration
DELETE FROM reward_definitions WHERE slug IN ('problem_500', 'course_10', 'early_bird', 'speed_demon');
