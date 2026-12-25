"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { RefreshCw } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useIdempotencyKey } from "@nayanjaiswal1/kit/hooks/use-idempotency-key";
import { regeneratePathAction } from "@/lib/paths/actions";

export function RegeneratePathButton({ pathId, label }: { pathId: string; label: string }) {
  const router = useRouter();
  const withKey = useIdempotencyKey();
  const [pending, setPending] = useState(false);

  async function handleClick() {
    setPending(true);
    const result = await withKey((key) => regeneratePathAction(pathId, key));
    setPending(false);
    if (!result.ok) {
      toast.error(result.error ?? "Couldn't start regeneration.");
      return;
    }
    toast.success("Regenerating your path…");
    router.refresh();
  }

  return (
    <Button disabled={pending} size="sm" variant="outline" onClick={handleClick}>
      <RefreshCw aria-hidden className="me-2 h-4 w-4" />
      {pending ? "Starting…" : label}
    </Button>
  );
}
