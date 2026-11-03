-- Accounts signed in on one browser (the Google-style account switcher).
-- device_hash is SHA-256 of the httpOnly device_id cookie; family_id is the
-- refresh_tokens family that account's session lives in. A link carries no
-- credential: switching mints a fresh token inside the family.
CREATE TABLE device_accounts (
    device_hash text NOT NULL,
    user_id uuid NOT NULL,
    family_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    last_used_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT device_accounts_pkey PRIMARY KEY (device_hash, user_id),
    CONSTRAINT device_accounts_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX idx_device_accounts_user ON device_accounts USING btree (user_id);
CREATE INDEX idx_device_accounts_family ON device_accounts USING btree (family_id);
