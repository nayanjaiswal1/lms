"use client";

import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { CalendarDays, ListChecks } from "lucide-react";

import { Segmented, type SegmentedOption } from "@nayanjaiswal1/kit/ui/segmented";
import ROUTES from "@/lib/routes";

type View = "questions" | "days";

const OPTIONS: SegmentedOption<View>[] = [
  { value: "questions", label: "Questions", icon: ListChecks },
  { value: "days", label: "By day", icon: CalendarDays },
];

export function NotebookViewSwitch() {
  const router = useRouter();
  const pathname = usePathname();
  const value: View = useSearchParams().get("view") === "days" ? "days" : "questions";
  if (pathname !== ROUTES.LEARNING_SUBJECTS) return null;
  return (
    <Segmented
      ariaLabel="Notebook view"
      className="w-fit"
      showLabels
      onChange={(v) => router.push(v === "days" ? `${ROUTES.LEARNING_SUBJECTS}?view=days` : ROUTES.LEARNING_SUBJECTS)}
      options={OPTIONS}
      value={value}
    />
  );
}
