DELETE FROM public.concept_links WHERE ref_type = 'question' AND source = 'backfill';
DELETE FROM public.concept_sections WHERE kind = 'note' AND source IN ('question', 'path');
UPDATE public.user_topics SET subject = NULL;
