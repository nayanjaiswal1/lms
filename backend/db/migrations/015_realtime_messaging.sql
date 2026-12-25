UPDATE public.messages SET read_at = created_at WHERE read_at IS NULL;

CREATE INDEX messages_unread_idx ON public.messages (thread_id, sender_id) WHERE read_at IS NULL;

CREATE FUNCTION public.notifications_realtime() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    PERFORM pg_notify('user_events', COALESCE(NEW.user_id, OLD.user_id)::text || '|notifications|');
    RETURN NULL;
END $$;

CREATE FUNCTION public.messages_realtime() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    PERFORM pg_notify('user_events', p.id::text || '|messages|' || NEW.thread_id::text)
    FROM conversations c, LATERAL (SELECT DISTINCT unnest(ARRAY[c.requester_id, c.counterpart_id, c.assigned_to]) AS id) p
    WHERE c.id = NEW.thread_id AND p.id IS NOT NULL;
    RETURN NULL;
END $$;

CREATE TRIGGER notifications_realtime AFTER INSERT OR UPDATE OF read_at OR DELETE ON public.notifications
    FOR EACH ROW EXECUTE FUNCTION public.notifications_realtime();
CREATE TRIGGER messages_realtime AFTER INSERT OR UPDATE OF read_at ON public.messages
    FOR EACH ROW EXECUTE FUNCTION public.messages_realtime();

CREATE TABLE public.group_mutes (
    group_id uuid NOT NULL REFERENCES public.groups(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    muted_until timestamp with time zone NOT NULL,
    muted_by uuid REFERENCES public.users(id) ON DELETE SET NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    PRIMARY KEY (group_id, user_id)
);
CREATE INDEX group_mutes_user_idx ON public.group_mutes (user_id);
CREATE INDEX group_mutes_muted_by_idx ON public.group_mutes (muted_by);

ALTER TABLE public.content_reports DROP CONSTRAINT content_reports_content_type_check;
ALTER TABLE public.content_reports ADD CONSTRAINT content_reports_content_type_check
    CHECK (content_type IN ('wiki_page', 'course_module', 'mentor', 'user', 'group_message', 'discussion_thread', 'discussion_reply'));
