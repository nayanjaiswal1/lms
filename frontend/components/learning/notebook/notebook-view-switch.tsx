"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { CalendarDays, GitCommitVertical, ListChecks } from "lucide-react";

import { Segmented, type SegmentedOption } from "@nayanjaiswal1/kit/ui/segmented";
import { FEATURES } from "@/lib/features";
import { useIsEntitled } from "@/lib/feature-context";
import ROUTES from "@/lib/routes";

type View = "questions" | "days" | "timeline";

const OPTIONS: SegmentedOption<View>[] = [
  { value: "questions", label: "Questions", icon: ListChecks },
  { value: "days", label: "By day", icon: CalendarDays },
  { value: "timeline", label: "Timeline", icon: GitCommitVertical },
];

export function NotebookViewSwitch() {
  const router = useRouter();
  const pathname = usePathname();
  const view = useSearchParams().get("view");
  const timelineOn = useIsEntitled(FEATURES.NOTEBOOK_TIMELINE);
  const value: View = view === "days" || view === "timeline" ? view : "questions";
  if (pathname !== ROUTES.LEARNING_SUBJECTS) return null;
  return (
    <Segmented
      ariaLabel="Notebook view"
      className="w-fit"
      showLabels
      onChange={(v) => router.push(v === "questions" ? ROUTES.LEARNING_SUBJECTS : `${ROUTES.LEARNING_SUBJECTS}?view=${v}`)}
      options={timelineOn ? OPTIONS : OPTIONS.filter((o) => o.value !== "timeline")}
      value={value}
    />
  );
}
