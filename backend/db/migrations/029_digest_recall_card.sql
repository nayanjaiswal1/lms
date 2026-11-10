ALTER TABLE revision_digests ADD COLUMN recall_card_id uuid REFERENCES srs_cards(id) ON DELETE SET NULL;
