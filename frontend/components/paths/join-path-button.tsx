"use client";

import { useState, useSyncExternalStore } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { FocusCheckDialog } from "@/components/shared/focus-check-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useFocusCheck } from "@/lib/learning-load/use-focus-check";
import { importGuestListProgressAction, subscribePathAction } from "@/lib/paths/actions";
import { clearGuest, readGuestDone, readGuestId } from "@/lib/paths/guest-progress";
import ROUTES from "@/lib/routes";

interface JoinPathButtonProps {
  pathId: string;
  slug: string;
  title: string;
  refs: string[];
}

const noSubscribe = () => () => {};

export function JoinPathButton({ pathId, slug, title, refs }: JoinPathButtonProps) {
  const router = useRouter();
  const focus = useFocusCheck();
  const [pending, setPending] = useState(false);
  const guestRefs = useSyncExternalStore(
    noSubscribe,
    () => JSON.stringify(readGuestDone("path", slug, refs)),
    () => "[]",
  );
  const guestCount = (JSON.parse(guestRefs) as string[]).length;

  async function handleJoin() {
    setPending(true);
    if (!(await focus.confirm(title, "Subscribe"))) {
      setPending(false);
      return;
    }
    const joined = await subscribePathAction(pathId);
    if (!joined.ok) {
      setPending(false);
      toast.error(joined.error ?? "Couldn't join this path. Please try again.");
      return;
    }
    if (guestCount > 0) {
      const imported = await importGuestListProgressAction(slug, pathId, readGuestDone("path", slug, refs), readGuestId());
      if (imported.ok) clearGuest("path", slug);
      else toast.error(imported.error ?? "Couldn't import your progress.");
    }
    router.push(ROUTES.learningPath(slug));
  }

  return (
    <>
      <Button disabled={pending} type="button" onClick={handleJoin}>
        {pending ? "Joining…" : guestCount > 0 ? `Subscribe & import ${guestCount} items` : "Subscribe & open"}
      </Button>
      <FocusCheckDialog {...focus.dialog} />
    </>
  );
}
