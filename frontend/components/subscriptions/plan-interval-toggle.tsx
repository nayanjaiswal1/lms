"use client";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Segmented } from "@nayanjaiswal1/kit/ui/segmented";
import { PLAN_INTERVAL_OPTIONS } from "@/lib/subscriptions/plans";
import { usePlanInterval } from "@/lib/subscriptions/use-plan-interval";

export function PlanIntervalToggle({ saving }: { saving: number }) {
  const [interval, setInterval] = usePlanInterval();
  return (
    <div className="flex flex-wrap items-center justify-center gap-3">
      <Segmented ariaLabel="Billing period" onChange={(v) => void setInterval(v)} options={PLAN_INTERVAL_OPTIONS} showLabels value={interval} />
      {saving > 0 && <Badge variant="outline">Save up to {saving}% yearly</Badge>}
    </div>
  );
}
