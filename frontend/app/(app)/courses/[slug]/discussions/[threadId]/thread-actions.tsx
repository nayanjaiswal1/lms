"use client";

import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ReportContentButton } from "@/components/shared/report-content-button";
import { deleteDiscussionAction, setFlagsAction, subscribeAction } from "@/lib/discussions/actions";
import type { DiscussionThread } from "@/lib/discussions/types";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

interface ThreadActionsProps {
  slug: string;
  thread: DiscussionThread;
  canModerate: boolean;
  canDelete: boolean;
}

export function ThreadActions({ slug, thread, canModerate, canDelete }: ThreadActionsProps) {
  const router = useRouter();

  async function run(work: Promise<ActionResult>, done: string) {
    const result = await work;
    if (result.error) {
      toast.error(result.error);
      return false;
    }
    toast.success(done);
    return true;
  }

  async function remove() {
    if (await run(deleteDiscussionAction(slug, thread.id), "Discussion deleted.")) router.push(ROUTES.courseDiscussions(slug));
  }

  return (
    <div className="flex flex-wrap gap-1">
      <Button size="sm" variant="ghost" onClick={() => void run(subscribeAction(slug, thread.id, !thread.subscribed), thread.subscribed ? "You won't get notified about new replies." : "You'll get notified about new replies.")}>
        {thread.subscribed ? "Unfollow" : "Follow"}
      </Button>
      {canModerate && (
        <>
          <Button size="sm" variant="ghost" onClick={() => void run(setFlagsAction(slug, thread.id, { is_pinned: !thread.is_pinned }), thread.is_pinned ? "Unpinned." : "Pinned.")}>
            {thread.is_pinned ? "Unpin" : "Pin"}
          </Button>
          <Button size="sm" variant="ghost" onClick={() => void run(setFlagsAction(slug, thread.id, { is_locked: !thread.is_locked }), thread.is_locked ? "Unlocked." : "Locked.")}>
            {thread.is_locked ? "Unlock" : "Lock"}
          </Button>
        </>
      )}
      {canDelete && <Button size="sm" variant="ghost" onClick={() => void remove()}>Delete</Button>}
      <ReportContentButton contentId={thread.id} contentType="discussion_thread" />
    </div>
  );
}
