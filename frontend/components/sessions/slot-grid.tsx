"use client";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { cn } from "@/lib/utils";
import type { Slot } from "@/lib/server/sessions";

interface SlotGridProps {
  slots: Slot[];
  selected: string | null;
  loading: boolean;
  onSelect: (startsAt: string) => void;
}

function formatTime(iso: string): string {
  return new Date(iso).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
}

export function SlotGrid({ slots, selected, loading, onSelect }: SlotGridProps) {
  if (loading) {
    return (
      <div aria-busy="true" aria-label="Loading available times" className="grid-responsive-4">
        {Array.from({ length: 8 }).map((_, i) => (
          <Skeleton className="h-10" key={i} />
        ))}
      </div>
    );
  }

  if (slots.length === 0) {
    return (
      <div className="empty-state py-8">
        <p className="text-sm">This mentor has no availability on this day.</p>
      </div>
    );
  }

  return (
    <div
      aria-label="Available times"
      className="grid-responsive-4"
      // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- grid of toggle buttons with aria-pressed, not a form field group with a legend
      role="group"
    >
      {slots.map((slot) => {
        const time = formatTime(slot.starts_at);
        const isSelected = selected === slot.starts_at;
        return (
          <Button
            aria-label={slot.taken ? `${time} — already booked` : `${time} — available`}
            aria-pressed={isSelected}
            className={cn("touch-target", slot.taken && "opacity-50 line-through")}
            disabled={slot.taken}
            key={slot.starts_at}
            size="sm"
            type="button"
            variant={isSelected ? "default" : slot.taken ? "secondary" : "outline"}
            onClick={() => onSelect(slot.starts_at)}
          >
            {time}
          </Button>
        );
      })}
    </div>
  );
}
