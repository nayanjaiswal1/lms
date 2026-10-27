"use client";

import { useState, useTransition } from "react";
import { usePathname, useRouter } from "next/navigation";
import { NotebookPen, PenLine } from "lucide-react";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { saveDiaryViewAction } from "@/app/(app)/diary/actions";
import type { DiaryView } from "@/lib/diary/views";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

const OPTIONS: Record<DiaryView, { label: string; href: string; icon: typeof PenLine }> = {
  diary: { label: "Diary", href: ROUTES.DIARY, icon: PenLine },
  journal: { label: "Journal", href: ROUTES.JOURNAL, icon: NotebookPen },
};

const ITEM_WIDTH = "6.5rem";

interface DiaryViewSwitchProps {
  views: DiaryView[];
}

// Lives in diary/layout.tsx, so it stays mounted across /diary <-> /diary/journal
// and the pill slides. The choice is saved before navigating: /diary opens the
// saved view, so going back to the diary must not race a stale "journal".
export function DiaryViewSwitch({ views }: DiaryViewSwitchProps) {
  const router = useRouter();
  const pathname = usePathname();
  const [pending, setPending] = useState<DiaryView | null>(null);
  const [isPending, startTransition] = useTransition();
  const current: DiaryView = pathname.startsWith(ROUTES.JOURNAL) ? "journal" : "diary";
  const active = isPending && pending ? pending : current;

  function choose(view: DiaryView) {
    if (view === current) return;
    setPending(view);
    startTransition(async () => {
      const result = await saveDiaryViewAction(view);
      // Remembering the view is a convenience; switching still happens without it.
      if (!result.ok) toast.error(`Couldn't remember this view: ${result.error ?? "try again later."}`);
      router.push(OPTIONS[view].href);
    });
  }

  return (
    <div
      className={cn("flex justify-center px-4 pt-4 sm:px-6 sm:pt-6 lg:px-8", current === "diary" && "diary-paper")}
    >
      <fieldset aria-label="Diary view" className="segmented">
        <span
          aria-hidden
          className="segmented-pill"
          style={{ "--i": views.indexOf(active), width: ITEM_WIDTH } as React.CSSProperties}
        />
        {views.map((view) => {
          const { label, icon: Icon } = OPTIONS[view];
          return (
            <Button
              aria-pressed={view === active}
              className="segmented-item gap-1.5 text-sm font-medium"
              key={view}
              style={{ width: ITEM_WIDTH }}
              type="button"
              variant="unstyled"
              onClick={() => choose(view)}
            >
              <Icon aria-hidden className="h-4 w-4" />
              {label}
            </Button>
          );
        })}
      </fieldset>
    </div>
  );
}
