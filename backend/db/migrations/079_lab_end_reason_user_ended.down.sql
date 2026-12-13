-- Intentionally a no-op: narrowing the check would need to rewrite or null existing 'user_ended' rows (data loss).
-- The wider constraint is harmless to older code.
SELECT 1;
