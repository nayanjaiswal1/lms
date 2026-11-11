ALTER TABLE revision_digests ADD COLUMN recall_card_id uuid REFERENCES srs_items(id) ON DELETE SET NULL;
