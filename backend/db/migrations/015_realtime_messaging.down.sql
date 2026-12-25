DELETE FROM public.content_reports WHERE content_type IN ('group_message', 'discussion_thread', 'discussion_reply');
ALTER TABLE public.content_reports DROP CONSTRAINT content_reports_content_type_check;
ALTER TABLE public.content_reports ADD CONSTRAINT content_reports_content_type_check
    CHECK (content_type IN ('wiki_page', 'course_module', 'mentor', 'user'));
DROP TABLE IF EXISTS public.group_mutes;
DROP TRIGGER IF EXISTS messages_realtime ON public.messages;
DROP TRIGGER IF EXISTS notifications_realtime ON public.notifications;
DROP FUNCTION IF EXISTS public.messages_realtime();
DROP FUNCTION IF EXISTS public.notifications_realtime();
DROP INDEX IF EXISTS public.messages_unread_idx;
