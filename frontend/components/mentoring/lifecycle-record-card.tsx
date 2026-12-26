import { StatusBadge } from "@/components/shared/status-badge";
import type { ReactNode } from "react";
import { formatDateTime } from "@/lib/tickets/format";

interface LifecycleRecordCardProps {
  status: string;
  timestamp: string;
  children: ReactNode;
}

export function LifecycleRecordCard({ status, timestamp, children }: LifecycleRecordCardProps) {
  return (
    <div className="card-base flex flex-col gap-3 p-4">
      <div className="flex-between gap-4">
        <StatusBadge status={status} />
        <span className="text-xs text-muted-foreground">{formatDateTime(timestamp)}</span>
      </div>
      {children}
    </div>
  );
}
