-- Optional student capacity per group, and the FIFO waitlist that fills it when a seat frees up.
ALTER TABLE groups ADD COLUMN max_members integer
    CONSTRAINT groups_max_members_check CHECK (max_members IS NULL OR max_members >= 1);

CREATE TABLE group_waitlist (
    group_id uuid NOT NULL,
    user_id uuid NOT NULL,
    added_at timestamp with time zone DEFAULT clock_timestamp() NOT NULL,
    added_by uuid,
    CONSTRAINT group_waitlist_pkey PRIMARY KEY (group_id, user_id),
    CONSTRAINT group_waitlist_group_fk FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    CONSTRAINT group_waitlist_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT group_waitlist_added_by_fk FOREIGN KEY (added_by) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX idx_group_waitlist_order ON group_waitlist (group_id, added_at, user_id);

ALTER TABLE group_member_details DROP CONSTRAINT group_member_details_status_check;
ALTER TABLE group_member_details ADD CONSTRAINT group_member_details_status_check
    CHECK (status IN ('pending', 'invited', 'resent', 'enrolled_existing', 'waitlisted', 'failed', 'skipped'));
