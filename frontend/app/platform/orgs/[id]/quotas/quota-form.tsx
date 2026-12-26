"use client";

import { useActionState } from "react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@nayanjaiswal1/kit/ui/select";
import { updateQuotaAction } from "@/app/platform/orgs/[id]/quotas/actions";
import type { OrgJobStats } from "@/lib/jobs/types";
import type { ActionResult } from "@/lib/server/api";

const PRIORITY_OPTIONS = [
  { value: "1", label: "1 — Critical" },
  { value: "2", label: "2 — High" },
  { value: "3", label: "3 — Normal" },
  { value: "4", label: "4 — Low" },
  { value: "5", label: "5 — Background" },
];

interface Props {
  orgID: string;
  current: OrgJobStats["quota"];
}

const initialState: ActionResult = {};

export function QuotaForm({ orgID, current }: Props) {
  const boundAction = updateQuotaAction.bind(null, orgID);
  const [state, formAction, pending] = useActionState(boundAction, initialState);

  return (
    <form action={formAction} className="form-stack max-w-sm" onReset={(e) => e.preventDefault()}>
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="max_concurrent">Max Concurrent Jobs</Label>
        <Input
          required
          defaultValue={current.max_concurrent}
          id="max_concurrent"
          max={50}
          min={1}
          name="max_concurrent"
          type="number"
        />
        <p className="text-xs text-muted-foreground">Range: 1–50</p>
      </div>

      <div className="flex flex-col gap-1.5">
        <Label htmlFor="max_queued">Max Queued Jobs</Label>
        <Input
          required
          defaultValue={current.max_queued}
          id="max_queued"
          max={1000}
          min={10}
          name="max_queued"
          type="number"
        />
        <p className="text-xs text-muted-foreground">Range: 10–1000</p>
      </div>

      <div className="flex flex-col gap-1.5">
        <Label htmlFor="priority_floor">Priority Floor</Label>
        <Select
          defaultValue={String(current.priority_floor)}
          name="priority_floor"
        >
          <SelectTrigger id="priority_floor">
            <SelectValue placeholder="Select priority…" />
          </SelectTrigger>
          <SelectContent>
            {PRIORITY_OPTIONS.map((opt) => (
              <SelectItem key={opt.value} value={opt.value}>
                {opt.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <p className="text-xs text-muted-foreground">
          Jobs below this priority will not be accepted.
        </p>
      </div>

      {state.error && (
        <p className="text-sm text-destructive" role="alert">
          {state.error}
        </p>
      )}
      {state.ok && (
        <output className="block text-sm text-foreground">
          Quota updated successfully.
        </output>
      )}

      <Button className="w-full sm:w-auto" disabled={pending} type="submit">
        {pending ? "Saving…" : "Save Quota"}
      </Button>
    </form>
  );
}
