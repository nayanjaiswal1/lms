"use client";

import { parseAsString, useQueryStates } from "nuqs";

import type { ReportOptions } from "@/lib/orgs/reports";

import { PickerField } from "../picker-field";

interface GroupFilterProps {
  groups: ReportOptions["groups"];
}

export function GroupFilter({ groups }: GroupFilterProps) {
  const [f, setF] = useQueryStates({ group_id: parseAsString, cursor: parseAsString }, { shallow: false });
  return (
    <div className="grid-responsive-4">
      <PickerField label="Group" onChange={(v) => setF({ group_id: v, cursor: null })} options={groups} value={f.group_id} />
    </div>
  );
}
