-- migrate-lint: allow-destructive rolls back the waitlist table and capacity column added in the up migration
DROP TABLE IF EXISTS group_waitlist;
ALTER TABLE groups DROP COLUMN IF EXISTS max_members;
UPDATE group_member_details SET status = 'pending' WHERE status = 'waitlisted';
ALTER TABLE group_member_details DROP CONSTRAINT group_member_details_status_check;
ALTER TABLE group_member_details ADD CONSTRAINT group_member_details_status_check
    CHECK (status IN ('pending', 'invited', 'resent', 'enrolled_existing', 'failed', 'skipped'));
