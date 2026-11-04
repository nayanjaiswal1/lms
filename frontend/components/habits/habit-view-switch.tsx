"use client";

import { LayoutGrid, PieChart } from "lucide-react";
import { parseAsStringLiteral, useQueryState } from "nuqs";
import { VIEWS } from "@/components/habits/habit-board";
import { Segmented, type SegmentedOption } from "@/components/shared/segmented";

const OPTIONS: SegmentedOption<(typeof VIEWS)[number]>[] = [
  { value: "wheel", label: "Wheel view", icon: PieChart },
  { value: "grid", label: "Grid view", icon: LayoutGrid },
];

// Same "view" query key/parser as HabitBoard's own useQueryState: nuqs keeps both
// in sync through the URL, so this can sit beside the page-level buttons.
export function HabitViewSwitch() {
  const [view, setView] = useQueryState("view", parseAsStringLiteral(VIEWS).withDefault("wheel"));
  return <Segmented ariaLabel="Habit view" options={OPTIONS} value={view} onChange={(v) => void setView(v)} />;
}
