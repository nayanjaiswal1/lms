ALTER TABLE public.conversations ADD COLUMN IF NOT EXISTS assigned_at timestamp with time zone;

UPDATE public.conversations c
SET assigned_at = (
    SELECT min(m.created_at) FROM public.messages m
    WHERE m.thread_id = c.id AND m.sender_id = c.assigned_to
)
WHERE c.assigned_to IS NOT NULL AND c.assigned_at IS NULL;
