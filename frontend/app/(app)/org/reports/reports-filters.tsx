"use client";

import { parseAsString, useQueryStates } from "nuqs";
import { Download } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { ReportOptions } from "@/lib/orgs/reports";
import { reportQuery } from "@/lib/orgs/reports";

const ALL = "all";

const FILTER_PARAMS = {
  group_id: parseAsString,
  course_id: parseAsString,
  from: parseAsString,
  to: parseAsString,
};

interface ReportsFiltersProps {
  options: ReportOptions;
}

/** Filter bar of the learner report. State lives in the URL; changing a filter drops the page cursor. */
export function ReportsFilters({ options }: ReportsFiltersProps) {
  const [f, setF] = useQueryStates(
    { ...FILTER_PARAMS, cursor: parseAsString },
    { shallow: false, clearOnDefault: true },
  );
  const set = (patch: Partial<Record<keyof typeof FILTER_PARAMS, string | null>>) =>
    setF({ ...patch, cursor: null });
  const exportHref = `/api/org-reports/export${reportQuery({
    group_id: f.group_id ?? undefined,
    course_id: f.course_id ?? undefined,
    from: f.from ?? undefined,
    to: f.to ?? undefined,
  })}`;

  return (
    <div className="grid-responsive-4 items-end gap-3">
      <PickerField
        label="Group"
        onChange={(v) => set({ group_id: v })}
        options={options.groups}
        value={f.group_id}
      />
      <PickerField
        label="Course"
        onChange={(v) => set({ course_id: v })}
        options={options.courses}
        value={f.course_id}
      />
      <div className="flex flex-col gap-1.5">
        <label className="text-xs text-muted-foreground" htmlFor="report-from">
          Active from
        </label>
        <Input
          id="report-from"
          max={f.to ?? undefined}
          onChange={(e) => set({ from: e.target.value || null })}
          type="date"
          value={f.from ?? ""}
        />
      </div>
      <div className="flex flex-col gap-1.5">
        <label className="text-xs text-muted-foreground" htmlFor="report-to">
          Active to
        </label>
        <Input
          id="report-to"
          min={f.from ?? undefined}
          onChange={(e) => set({ to: e.target.value || null })}
          type="date"
          value={f.to ?? ""}
        />
      </div>
      <Button asChild className="touch-target" variant="outline">
        <a download href={exportHref}>
          <Download aria-hidden className="mr-2 h-4 w-4" />
          Export CSV
        </a>
      </Button>
    </div>
  );
}

interface PickerFieldProps {
  label: string;
  options: { id: string; label: string }[];
  value: string | null;
  onChange: (value: string | null) => void;
}

function PickerField({ label, options, value, onChange }: PickerFieldProps) {
  return (
    <div className="flex flex-col gap-1.5">
      <span className="text-xs text-muted-foreground">{label}</span>
      <Select onValueChange={(v) => onChange(v === ALL ? null : v)} value={value ?? ALL}>
        <SelectTrigger aria-label={label}>
          <SelectValue />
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
