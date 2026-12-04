"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import * as React from "react";
import { toast } from "sonner";

import { cn } from "@/lib/utils";
import { getMentorSlotsAction, type Slot } from "@/lib/server/sessions";
import { SlotGrid } from "./slot-grid";

const DAYS_AHEAD = 14;

interface DayOption {
  key: string;
  weekday: string;
  dayLabel: string;
}

function dateKey(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
}

function buildDayOptions(): DayOption[] {
  const today = new Date();
  return Array.from({ length: DAYS_AHEAD }, (_, i) => {
    const d = new Date(today.getFullYear(), today.getMonth(), today.getDate() + i);
    return {
      key: dateKey(d),
      weekday: d.toLocaleDateString(undefined, { weekday: "short" }),
      dayLabel: d.toLocaleDateString(undefined, { day: "numeric", month: "short" }),
    };
  });
}

function dayBounds(key: string): { from: string; to: string } {
  const [y, m, d] = key.split("-").map(Number);
  return {
    from: new Date(y, m - 1, d, 0, 0, 0, 0).toISOString(),
    to: new Date(y, m - 1, d, 23, 59, 59, 999).toISOString(),
  };
}

interface DayView {
  day: string;
  slots: Slot[];
  loading: boolean;
  selected: string | null;
}

interface SlotPickerProps {
  mentorId: string;
  onSelect: (slot: Slot | null) => void;
}

export function SlotPicker({ mentorId, onSelect }: SlotPickerProps) {
  const days = React.useMemo(() => buildDayOptions(), []);

  const [view, setView] = React.useState<DayView>({
    day: days[0].key,
    slots: [],
    loading: false,
    selected: null,
  });

  const latest = React.useRef("");

  const loadDay = React.useCallback(
    async (day: string) => {
      if (!mentorId) return;
      const token = `${mentorId}|${day}`;
      latest.current = token;
      setView((v) => ({ ...v, day, loading: true, selected: null }));

      const { from, to } = dayBounds(day);
      const result = await getMentorSlotsAction(mentorId, from, to);
      if (latest.current !== token) return;

      if (!result.ok || !result.data) {
        toast.error(result.error ?? "Couldn't load times for that day.");
        setView((v) => ({ ...v, loading: false, slots: [] }));
        return;
      }
      const { slots } = result.data;
      setView((v) => ({ ...v, loading: false, slots }));
    },
    [mentorId, setView],
  );

  const loadedFor = React.useRef<string | null>(null);
  React.useEffect(() => {
    if (loadedFor.current === mentorId) return;
    loadedFor.current = mentorId;
    const kickoff = setTimeout(() => void loadDay(days[0].key), 0);
    return () => clearTimeout(kickoff);
  }, [loadDay, days, mentorId]);

  return (
    <>
      <div aria-label="Choose a day" className="flex gap-2 overflow-x-auto pb-2" role="tablist">
        {days.map((d) => (
          <Button aria-selected={view.day === d.key}
            className={cn(
              "flex min-w-16 shrink-0 flex-col items-center gap-0.5 rounded-md border border-border px-3 py-2 text-sm transition-colors duration-fast touch-target",
              view.day === d.key
                ? "border-primary bg-primary text-primary-foreground"
                : "bg-background hover:bg-accent hover:text-accent-foreground",
            )}
            key={d.key}
            role="tab"
            type="button"
            variant="unstyled"
            onClick={() => {
              onSelect(null);
              void loadDay(d.key);
            }}
          >
            <span className="text-xs uppercase tracking-wide opacity-80">{d.weekday}</span>
            <span className="font-semibold">{d.dayLabel}</span>
          </Button>
        ))}
      </div>

      <SlotGrid
        loading={view.loading}
        selected={view.selected}
        slots={view.slots}
        onSelect={(startsAt) => {
          setView((v) => ({ ...v, selected: startsAt }));
          onSelect(view.slots.find((s) => s.starts_at === startsAt) ?? null);
        }}
      />
    </>
  );
}
