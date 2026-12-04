"use client";

import { useQueryState } from "nuqs";
import { LayoutGrid, ListTodo } from "lucide-react";
import { Segmented, type SegmentedOption } from "@nayanjaiswal1/kit/ui/segmented";

type JournalView = "timeline" | "topics";

const OPTIONS: SegmentedOption<JournalView>[] = [
  { value: "timeline", label: "Timeline", icon: ListTodo },
  { value: "topics", label: "Topics", icon: LayoutGrid },
];

export function JournalViewTabs() {
  const [view, setView] = useQueryState("view", { defaultValue: "timeline", shallow: false });
  return (
    <Segmented
      ariaLabel="Journal view"
      itemWidth="7rem"
      options={OPTIONS}
      showLabels
      value={view === "topics" ? "topics" : "timeline"}
      onChange={(v) => void setView(v === "timeline" ? null : v)}
    />
  );
}
