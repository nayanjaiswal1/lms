"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";

import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Switch } from "@/components/ui/switch";
import { FEATURE_META, type Feature } from "@/lib/features";
import type { PlanLimit } from "@/lib/server/entitlements";
import { updatePlanLimitAction } from "./limits-actions";

// Quota keys are not FEATURES.* gates, so FEATURE_META has no entry for them.
const QUOTA_LABELS: Record<string, string> = {
  lab_sessions_concurrent: "Concurrent lab sessions",
  lab_hours: "Lab hours per month",
  login_sessions: "Signed-in devices",
  storage_bytes: "Course file storage",
};

// Keys stored in bytes are edited in MB.
const BYTES_PER_MB = 1024 * 1024;
const MB_KEYS = new Set(["storage_bytes"]);

function labelFor(key: string): string {
  return FEATURE_META[key as Feature]?.label ?? QUOTA_LABELS[key] ?? key;
}

interface PlanLimitRowProps {
  tierId: string;
  limit: PlanLimit;
}

export function PlanLimitRow({ tierId, limit }: PlanLimitRowProps) {
  const [isPending, startTransition] = useTransition();
  const [boolValue, setBoolValue] = useState(limit.bool_value ?? false);
  const unit = MB_KEYS.has(limit.feature_key) ? BYTES_PER_MB : 1;
  const shown = String(Math.round((limit.numeric_value ?? 0) / unit));
  const [numericValue, setNumericValue] = useState(shown);

  if (limit.kind === "gate") {
    return (
      <div className="flex-between gap-4 border-b border-border py-3 last:border-0">
        <p className="text-sm font-medium text-foreground">{labelFor(limit.feature_key)}</p>
        <Switch
          aria-label={`Toggle ${labelFor(limit.feature_key)}`}
          checked={boolValue}
          disabled={isPending}
          onCheckedChange={(next) => {
            const prev = boolValue;
            setBoolValue(next);
            startTransition(async () => {
              const res = await updatePlanLimitAction(tierId, limit.feature_key, { kind: "gate", bool_value: next });
              if (res.error) {
                setBoolValue(prev);
                toast.error(res.error);
                return;
              }
              toast.success(`${labelFor(limit.feature_key)} updated.`);
            });
          }}
        />
      </div>
    );
  }

  return (
    <div className="flex-between gap-4 border-b border-border py-3 last:border-0">
      <p className="text-sm font-medium text-foreground">{labelFor(limit.feature_key)}</p>
      <div className="flex items-center gap-2">
        <Input
          className="w-24"
          disabled={isPending}
          min={0}
          type="number"
          value={numericValue}
          onBlur={() => {
            const parsed = Number(numericValue);
            if (!Number.isFinite(parsed) || parsed < 0 || parsed * unit === limit.numeric_value) return;
            startTransition(async () => {
              const res = await updatePlanLimitAction(tierId, limit.feature_key, {
                kind: "quota",
                numeric_value: Math.round(parsed * unit),
                period: limit.period,
              });
              if (res.error) {
                setNumericValue(shown);
                toast.error(res.error);
                return;
              }
              toast.success(`${labelFor(limit.feature_key)} updated.`);
            });
          }}
          onChange={(e) => setNumericValue(e.target.value)}
        />
        <span className="text-xs text-muted-foreground">{unit === 1 ? `/ ${limit.period}` : "MB"}</span>
      </div>
    </div>
  );
}
