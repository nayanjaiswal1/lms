"use client";

import { useState } from "react";
import { Heart } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { DebouncedSaver } from "@nayanjaiswal1/kit/lib/debounced-saver";
import { saveWishlistAction } from "@/lib/courses/wishlist-actions";
import { cn } from "@/lib/utils";
import { useI18n } from "@/lib/i18n/context";

const saver = new DebouncedSaver<Record<string, boolean>>(saveWishlistAction, {
  onError: (message) => toast.error(`${message} Reload to see your wishlist.`),
});
if (typeof document !== "undefined") saver.flushWhenHidden();

interface WishlistButtonProps {
  courseId: string;
  initial: boolean;
}

export function WishlistButton({ courseId, initial }: WishlistButtonProps) {
  const { t } = useI18n();
  const [on, setOn] = useState(initial);

  const set = (next: boolean) => {
    setOn(next);
    saver.queue({ [courseId]: next }, { [courseId]: initial });
  };

  const toggle = () => {
    const next = !on;
    set(next);
    if (!next) toast(t("Removed from wishlist."), { action: { label: t("Undo"), onClick: () => set(true) } });
  };

  return (
    <Button aria-label={on ? t("Remove from wishlist") : t("Add to wishlist")} aria-pressed={on} data-wishlist={on ? "on" : "off"} size="icon" variant="ghost" onClick={toggle}>
      <Heart aria-hidden className={cn("h-5 w-5", on && "fill-destructive text-destructive")} />
    </Button>
  );
}
