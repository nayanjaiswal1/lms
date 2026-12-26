"use client";

import { useTransition } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { retryMeetingLinkAction, type MentorSession } from "@/lib/server/sessions";

interface MeetingLinkStatusProps {
  session: MentorSession;
  canRetry?: boolean;
}

export function MeetingLinkStatus({ session, canRetry = false }: MeetingLinkStatusProps) {
  const [pending, startTransition] = useTransition();
  if (session.status !== "scheduled") return null;
  if (session.link_status === "pending" && !session.meeting_url) {
    return <p className="text-sm text-muted-foreground">Meeting link pending</p>;
  }
  if (session.link_status !== "failed") return null;

  function retry() {
    startTransition(async () => {
      const result = await retryMeetingLinkAction(session.id);
      if (result.error) toast.error(result.error);
      else toast.success("Trying again. The link shows up here in a minute or two.");
    });
  }

  if (!canRetry) {
    return session.meeting_url ? null : <p className="text-sm text-muted-foreground">No meeting link yet</p>;
  }
  return (
    <div className="relative z-raised space-y-2">
      <p className="text-sm text-destructive">
        {session.meeting_url ? "The meeting room was not updated." : "The meeting link was not created."} {session.link_error}
      </p>
      <Button disabled={pending} size="sm" variant="outline" onClick={retry}>{pending ? "Trying…" : "Try again"}</Button>
    </div>
  );
}
