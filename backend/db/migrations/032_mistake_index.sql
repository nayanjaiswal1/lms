-- Mistake ledger reads (List/Summary status windows, newest-first) filter learning_annotations by
-- user + annotation_type='mistake'; the existing (user_id, source_type, source_id) index cannot serve that.
CREATE INDEX idx_learning_annotations_user_mistakes ON learning_annotations (user_id, created_at DESC) WHERE annotation_type = 'mistake';
