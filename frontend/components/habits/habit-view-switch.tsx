"use client";

import { LayoutGrid, PieChart } from "lucide-react";
import { parseAsStringLiteral, useQueryState } from "nuqs";
import { VIEWS } from "@/components/habits/habit-board";
import { Segmented, type SegmentedOption } from "@nayanjaiswal1/kit/ui/segmented";

const OPTIONS: SegmentedOption<(typeof VIEWS)[number]>[] = [
  { value: "wheel", label: "Wheel view", icon: PieChart },
  { value: "grid", label: "Grid view", icon: LayoutGrid },
];

export function HabitViewSwitch() {
  const [view, setView] = useQueryState("view", parseAsStringLiteral(VIEWS).withDefault("wheel"));
  return <Segmented ariaLabel="Habit view" options={OPTIONS} value={view} onChange={(v) => void setView(v)} />;
}
