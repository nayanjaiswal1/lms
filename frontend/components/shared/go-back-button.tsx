"use client";

import { useRouter } from "next/navigation";
import { useSyncExternalStore } from "react";
import { ArrowLeft } from "lucide-react";
import { Button } from "@/components/ui/button";

const subscribe = () => () => {};
const cameFromThisApp = () => document.referrer.startsWith(window.location.origin);

/** Back to the previous page, shown only when the visitor arrived from a page of this app (not an external link or a typed URL). */
export function GoBackButton() {
  const router = useRouter();
  const show = useSyncExternalStore(subscribe, cameFromThisApp, () => false);
  if (!show) return null;

  return (
    <Button variant="outline" onClick={() => router.back()}>
      <ArrowLeft aria-hidden className="h-4 w-4" />
      Go back
    </Button>
  );
}
