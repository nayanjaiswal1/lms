"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { forkRoadmapAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";

export function ForkRoadmapButton({ pathId }: { pathId: string }) {
  const router = useRouter();
  const [pending, setPending] = useState(false);

  async function handleFork() {
    setPending(true);
    const result = await forkRoadmapAction(pathId);
    setPending(false);
    if (!result.ok || !result.data) {
      toast.error(result.error ?? "Couldn't copy this roadmap.");
      return;
    }
    toast.success("Roadmap added to your list.");
    router.push(ROUTES.learningPath(result.data.slug));
  }

  return (
    <Button disabled={pending} size="sm" onClick={handleFork}>
      {pending ? "Copying…" : "Start this roadmap"}
    </Button>
  );
}
