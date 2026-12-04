"use client";

import { useState } from "react";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { DURATION_UNIT_OPTIONS } from "@/lib/constants";
import { splitDays, toDays, type DurationUnit } from "@/lib/paths/duration";

interface DurationFieldProps {
  id: string;
  /** Current duration in days (null/undefined = none). */
  initialDays?: number | null;
  disabled?: boolean;
  /** Called with the duration in days (0 = none) on every change. */
  onChange?: (days: number) => void;
  /** Also submits the days as a form field of this name (for forms read through FormData). */
  name?: string;
}

/** A number and a unit; the path stores days. Leave the number empty for an open-ended path. */
export function DurationField({ id, initialDays, disabled, onChange, name }: DurationFieldProps) {
  const [{ value, unit }, setDraft] = useState(() => splitDays(initialDays));
  const days = toDays(value, unit);

  function update(next: { value: string; unit: DurationUnit }) {
    setDraft(next);
    onChange?.(toDays(next.value, next.unit));
  }

  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={id}>Duration</Label>
      <div className="flex gap-2">
        <Input
          className="w-28"
          disabled={disabled}
          id={id}
          inputMode="numeric"
          min={1}
          placeholder="e.g. 12"
          type="number"
          value={value}
          onChange={(e) => update({ value: e.target.value, unit })}
        />
        <Select disabled={disabled} value={unit} onValueChange={(u) => update({ value, unit: u as DurationUnit })}>
          <SelectTrigger aria-label="Duration unit" className="w-32">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {DURATION_UNIT_OPTIONS.map((o) => (
              <SelectItem key={o.value} value={o.value}>
                {o.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      {name && <input name={name} type="hidden" value={days || ""} />}
    </div>
  );
}
