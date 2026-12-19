"use client";

import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useSyncExternalStore } from "react";
import { X } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { FEATURES } from "@/lib/features";
import { useIsEntitled } from "@/lib/feature-context";
import { closeTab, serverTabs, subscribeTabs, tabsSnapshot } from "@/lib/learning/editor-tabs";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

const TAB = "flex h-9 shrink-0 items-center border-r border-border border-t-2 text-sm";

export function EditorTabs() {
  const router = useRouter();
  const path = usePathname();
  const params = useSearchParams();
  const timelineOn = useIsEntitled(FEATURES.NOTEBOOK_TIMELINE);
  const open = useSyncExternalStore(subscribeTabs, tabsSnapshot, serverTabs);
  const view = params.get("view") ?? "";
  const question = params.get("question");
  const here = question ? `${path}?question=${question}` : path;
  const onSubjects = path === ROUTES.LEARNING_SUBJECTS;
  const views = [
    { label: "Notebook", href: ROUTES.LEARNING_SUBJECTS, active: onSubjects && !view && !question },
    { label: "By day", href: `${ROUTES.LEARNING_SUBJECTS}?view=days`, active: onSubjects && view === "days" },
    ...(timelineOn ? [{ label: "Timeline", href: `${ROUTES.LEARNING_SUBJECTS}?view=timeline`, active: onSubjects && view === "timeline" }] : []),
  ];
  const tone = (active: boolean) => (active ? "border-t-primary bg-background text-foreground" : "border-t-transparent bg-muted/40 text-muted-foreground hover:text-foreground");

  const close = (href: string) => {
    const index = open.findIndex((t) => t.href === href);
    closeTab(href);
    if (href === here) router.push(open[index + 1]?.href ?? open[index - 1]?.href ?? ROUTES.LEARNING_SUBJECTS);
  };

  return (
    <nav aria-label="Open pages" className="sticky top-(--header-height) z-raised lg:-mt-8 mb-6 flex overflow-x-auto border-b border-border bg-background lg:-ml-8 lg:-mr-8">
      {views.map((v) => (
        <Link aria-current={v.active ? "page" : undefined} className={cn(TAB, "px-4", tone(v.active))} href={v.href} key={v.href}>
          {v.label}
        </Link>
      ))}
      {open.map((t) => (
        <div className={cn(TAB, "max-w-56 pl-3", tone(t.href === here))} key={t.href}>
          <Link aria-current={t.href === here ? "page" : undefined} className="truncate" href={t.href}>
            {t.title}
          </Link>
          <Button aria-label={`Close ${t.title}`} className="ml-1 h-6 min-h-0 w-6 min-w-0 p-0" onClick={() => close(t.href)} size="icon" type="button" variant="ghost">
            <X aria-hidden className="size-3.5" />
          </Button>
        </div>
      ))}
    </nav>
  );
}
