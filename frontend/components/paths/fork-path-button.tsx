"use client";

import { useTransition } from "react";
import { useRouter } from "next/navigation";
import { GitFork } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PATH_PLAN_COPY } from "@/lib/constants";
import { forkPathAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";

/** Copies a path someone else owns into the viewer's own paths and opens the copy. */
export function ForkPathButton({ pathId }: { pathId: string }) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();

  function fork() {
    startTransition(async () => {
      const result = await forkPathAction(pathId);
      if (!result.ok || !result.data) {
        toast.error(result.error ?? PATH_PLAN_COPY.forkFailed);
        return;
      }
      toast.success(PATH_PLAN_COPY.forked);
      router.push(ROUTES.learningPath(result.data.slug));
    });
  }

  return (
    <Button disabled={pending} size="sm" type="button" variant="outline" onClick={fork}>
      <GitFork aria-hidden className="h-4 w-4" />
      {pending ? PATH_PLAN_COPY.forking : PATH_PLAN_COPY.fork}
    </Button>
  );
}
