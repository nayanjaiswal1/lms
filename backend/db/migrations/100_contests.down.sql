-- migrate-lint: allow-destructive removes coding contests added in 100, with their submissions and results
DELETE FROM user_achievements WHERE reward_definition_id IN (SELECT id FROM reward_definitions WHERE slug = 'contest_winner');
DELETE FROM reward_definitions WHERE slug = 'contest_winner';
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code = 'contests.manage');
DELETE FROM permissions WHERE code = 'contests.manage';
DROP TABLE IF EXISTS contest_results;
DROP TABLE IF EXISTS contest_submissions;
DROP TABLE IF EXISTS contest_participants;
DROP TABLE IF EXISTS contest_problems;
DROP TABLE IF EXISTS contests;
