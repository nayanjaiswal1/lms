"use client";

import { useRouter } from "next/navigation";
import { CalendarDays, ListChecks } from "lucide-react";

import { Segmented, type SegmentedOption } from "@nayanjaiswal1/kit/ui/segmented";
import ROUTES from "@/lib/routes";

type View = "questions" | "days";

const OPTIONS: SegmentedOption<View>[] = [
  { value: "questions", label: "Questions", icon: ListChecks },
  { value: "days", label: "By day", icon: CalendarDays },
];

export function NotebookViewSwitch({ value }: { value: View }) {
  const router = useRouter();
  return (
    <Segmented
      ariaLabel="Notebook view"
      onChange={(v) => router.push(v === "days" ? `${ROUTES.LEARNING_SUBJECTS}?view=days` : ROUTES.LEARNING_SUBJECTS)}
      options={OPTIONS}
      value={value}
    />
  );
}
