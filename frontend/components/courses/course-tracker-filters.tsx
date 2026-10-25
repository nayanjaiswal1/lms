"use client";

import { useSearchParams } from "next/navigation";
import { FilterChip, type FilterOption } from "@/components/shared/filter-chip";
import { MODULE_TYPE_LABEL } from "@/lib/courses/module-types";

export const COURSE_STATUS_VALUES = ["all", "todo", "done"] as const;
export type CourseStatus = (typeof COURSE_STATUS_VALUES)[number];

const STATUS_LABEL: Record<CourseStatus, string> = { all: "All", todo: "To do", done: "Done" };
const ALL_TYPES = "all";

interface CourseTrackerFiltersProps {
  status: CourseStatus;
  /** A module type, or "all". */
  type: string;
  /** The module types this course actually has. */
  types: string[];
}

/** Status and Type chips; the choice lives in the URL, so a refresh or a shared link keeps it. */
export function CourseTrackerFilters({ status, type, types }: CourseTrackerFiltersProps) {
  const current = useSearchParams();
  const hrefFor = (key: string, value: string) => {
    const qs = new URLSearchParams(current.toString());
    if (value === "all") qs.delete(key);
    else qs.set(key, value);
    return `?${qs.toString()}`;
  };
  const statusOptions: FilterOption[] = COURSE_STATUS_VALUES.map((v) => ({ label: STATUS_LABEL[v], href: hrefFor("status", v), active: v === status }));
  const typeOptions: FilterOption[] = [ALL_TYPES, ...types].map((v) => ({
    label: v === ALL_TYPES ? "All" : (MODULE_TYPE_LABEL[v] ?? v),
    href: hrefFor("type", v),
    active: v === type,
  }));
  return (
    <>
      <FilterChip filtered={status !== "all"} label="Status" options={statusOptions} />
      {types.length > 1 && <FilterChip filtered={type !== ALL_TYPES} label="Type" options={typeOptions} />}
    </>
  );
}
