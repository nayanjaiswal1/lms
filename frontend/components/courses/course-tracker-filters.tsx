"use client";

import { useSearchParams } from "next/navigation";
import { FilterChip, type FilterOption } from "@nayanjaiswal1/kit/ui/filter-chip";
import type { MessageKey } from "@/lib/i18n/messages/en";
import { MODULE_TYPE_LABEL } from "@/lib/courses/module-types";
import { useI18n } from "@/lib/i18n/context";

export const COURSE_STATUS_VALUES = ["all", "todo", "done"] as const;
type CourseStatus = (typeof COURSE_STATUS_VALUES)[number];

const STATUS_LABEL: Record<CourseStatus, MessageKey> = { all: "All", todo: "To do", done: "Done" };
const ALL_TYPES = "all";

interface CourseTrackerFiltersProps {
  status: CourseStatus;
  type: string;
  types: string[];
}

export function CourseTrackerFilters({ status, type, types }: CourseTrackerFiltersProps) {
  const { t, text } = useI18n();
  const current = useSearchParams();
  const hrefFor = (key: string, value: string) => {
    const qs = new URLSearchParams(current.toString());
    if (value === "all") qs.delete(key);
    else qs.set(key, value);
    return `?${qs.toString()}`;
  };
  const statusOptions: FilterOption[] = COURSE_STATUS_VALUES.map((v) => ({ label: t(STATUS_LABEL[v]), href: hrefFor("status", v), active: v === status }));
  const typeOptions: FilterOption[] = [ALL_TYPES, ...types].map((v) => ({
    label: v === ALL_TYPES ? t("All") : text(MODULE_TYPE_LABEL[v] ?? v),
    href: hrefFor("type", v),
    active: v === type,
  }));
  return (
    <>
      <FilterChip filtered={status !== "all"} label={t("Status")} options={statusOptions} />
      {types.length > 1 && <FilterChip filtered={type !== ALL_TYPES} label={t("Type")} options={typeOptions} />}
    </>
  );
}
