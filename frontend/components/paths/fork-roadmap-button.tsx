"use client";

import { useState, useSyncExternalStore } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { FocusCheckDialog } from "@/components/shared/focus-check-dialog";
import { Button } from "@/components/ui/button";
import { useFocusCheck } from "@/lib/learning-load/use-focus-check";
import { forkRoadmapAction, importGuestProgressAction } from "@/lib/paths/actions";
import { clearGuest, readGuestDone, readGuestId } from "@/lib/paths/guest-progress";
import { positionsOf } from "@/lib/paths/progress-link";
import ROUTES from "@/lib/routes";

interface ForkRoadmapButtonProps {
  pathId: string;
  /** Roadmap name, for the "add one more?" check. */
  title: string;
  /** The source roadmap's slug and item refs in path order: lets progress ticked as a guest be imported. */
  slug?: string;
  refs?: string[];
}

const noSubscribe = () => () => {};

export function ForkRoadmapButton({ pathId, title, slug, refs = [] }: ForkRoadmapButtonProps) {
  const router = useRouter();
  const focus = useFocusCheck();
  const [pending, setPending] = useState(false);
  // How many items this browser ticked as a guest on the source roadmap (0 on the server render).
  const guestCount = useSyncExternalStore(
    noSubscribe,
    () => (slug ? readGuestDone("path", slug, refs).length : 0),
    () => 0,
  );

  async function handleFork() {
    setPending(true);
    if (!(await focus.confirm(title, "Start"))) {
      setPending(false);
      return;
    }
    const result = await forkRoadmapAction(pathId);
    if (!result.ok || !result.data) {
      setPending(false);
      toast.error(result.error ?? "Couldn't copy this roadmap.");
      return;
    }
    if (slug && guestCount > 0) {
      const positions = positionsOf(new Set(readGuestDone("path", slug, refs)), refs);
      const imported = await importGuestProgressAction(result.data.slug, result.data.id, positions, readGuestId());
      if (imported.ok) clearGuest("path", slug);
      else toast.error(imported.error ?? "Couldn't import your progress.");
    }
    setPending(false);
    toast.success("Roadmap added to your list.");
    router.push(ROUTES.learningPath(result.data.slug));
  }

  return (
    <>
      <Button disabled={pending} size="sm" onClick={handleFork}>
        {pending ? "Copying…" : guestCount > 0 ? `Start & import ${guestCount} items` : "Start this roadmap"}
      </Button>
      <FocusCheckDialog {...focus.dialog} />
    </>
  );
}
