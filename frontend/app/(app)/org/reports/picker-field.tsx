"use client";

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";

const ALL = "all";

interface PickerFieldProps {
  label: string;
  options: { id: string; label: string }[];
  value: string | null;
  onChange: (value: string | null) => void;
}

export function PickerField({ label, options, value, onChange }: PickerFieldProps) {
  return (
    <div className="flex flex-col gap-1.5">
      <span className="text-xs text-muted-foreground">{label}</span>
      <Select onValueChange={(v) => onChange(v === ALL ? null : v)} value={value ?? ALL}>
        <SelectTrigger aria-label={label}>
          <SelectValue>{options.find((o) => o.id === value)?.label ?? "All"}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ALL}>All</SelectItem>
          {options.map((o) => (
            <SelectItem key={o.id} value={o.id}>
              {o.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );
}
