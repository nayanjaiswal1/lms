"use client";

import { useEffect, useRef } from "react";
import { DailyHabitWheel } from "@/components/habits/daily-habit-wheel";
import { GymPerformanceCard } from "@/components/habits/gym-performance-card";
import { HabitGrid } from "@/components/habits/habit-grid";
import { ReadingProgressCard } from "@/components/habits/reading-progress-card";
import { SleepQualityCard } from "@/components/habits/sleep-quality-chart";
import { monthLabel } from "@/lib/habits/dates";
import type { MetadataByKey } from "@/lib/habits/summaries";
import type { Habit } from "@/lib/server/habits";

interface HabitPrintExportProps {
  habits: Habit[];
  month: string;
  counts: Map<string, number>;
  metadata: MetadataByKey;
}

const noop = () => {};
const noopAsync = async () => false;

const MIN_ROW_HEIGHT_PX = 36;

export function HabitPrintExport({ habits, month, counts, metadata }: HabitPrintExportProps) {
  const wheelRef = useRef<HTMLDivElement | null>(null);
  const gridRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    function scaleWheel() {
      const el = wheelRef.current;
      const box = el?.parentElement;
      if (!el || !box) return;
      el.style.zoom = "";
      const { width: boxWidth, height: boxHeight } = box.getBoundingClientRect();
      const { width, height } = el.getBoundingClientRect();
      if (width === 0 || height === 0 || boxWidth === 0 || boxHeight === 0) return;
      el.style.zoom = String(Math.min(boxWidth / width, boxHeight / height));
    }

    function scaleGrid() {
      const el = gridRef.current;
      const box = el?.parentElement;
      const rows = habits.length;
      if (!el || !box || !rows) return;
      el.style.zoom = "";
      el.style.removeProperty("--habit-print-row-height");
      const headerHeight = el.querySelector("thead")?.getBoundingClientRect().height;
      const { width: boxWidth, height: boxHeight } = box.getBoundingClientRect();
      const { width, height } = el.getBoundingClientRect();
      if (!headerHeight || width === 0 || height === 0 || boxWidth === 0 || boxHeight === 0) return;

      const targetHeight = (boxHeight / boxWidth) * width;
      const rowHeight = Math.max((targetHeight - headerHeight) / rows, MIN_ROW_HEIGHT_PX);
      el.style.setProperty("--habit-print-row-height", `${rowHeight}px`);

      const grown = el.getBoundingClientRect();
      el.style.zoom = String(Math.min(boxWidth / grown.width, boxHeight / grown.height));
    }

    function scaleToFit() {
      scaleWheel();
      scaleGrid();
    }
    window.addEventListener("beforeprint", scaleToFit);
    return () => window.removeEventListener("beforeprint", scaleToFit);
  }, [habits.length]);

  return (
    <div
      aria-hidden
      // eslint-disable-next-line no-restricted-syntax -- off-screen print-only measuring box, never seen on any real viewport
      className="fixed left-[-9999px] top-0 w-[720px] print:static print:left-auto print:top-auto print:w-full"
    >
      <section className="habit-print-page habit-print-landscape habit-print-fill">
        <h2 className="habits-journal-headline mb-4 text-lg font-semibold">{monthLabel(month)} — Habit Wheel</h2>
        <div className="habit-print-fill-body">
          <div ref={wheelRef}>
            <DailyHabitWheel
              counts={counts}
              editable={false}
              habits={habits}
              month={month}
              onColorChange={noop}
              onDelete={noop}
              onToggle={noop}
            />
          </div>
        </div>
      </section>
      <section className="habit-print-page habit-print-landscape habit-print-fill">
        <h2 className="habits-journal-headline mb-4 text-lg font-semibold">{monthLabel(month)} — Habit Grid</h2>
        <div className="habit-print-fill-body">
          <div ref={gridRef}>
            <HabitGrid
              counts={counts}
              habits={habits}
              metadata={metadata}
              month={month}
              onCustomize={noopAsync}
              onDelete={noop}
              onSaveMetadata={noopAsync}
              onToggle={noop}
            />
          </div>
        </div>
      </section>
      <section className="habit-print-page">
        <SleepQualityCard habits={habits} metadata={metadata} month={month} />
      </section>
      <section className="habit-print-page">
        <GymPerformanceCard habits={habits} metadata={metadata} month={month} />
      </section>
      <section>
        <ReadingProgressCard habits={habits} metadata={metadata} month={month} />
      </section>
    </div>
  );
}
