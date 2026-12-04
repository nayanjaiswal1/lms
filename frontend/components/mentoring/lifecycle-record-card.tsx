import type { ReactNode } from "react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { formatDateTime } from "@/lib/tickets/format";

interface LifecycleRecordCardProps {
  status: string;
  variant: "default" | "secondary" | "outline" | "destructive";
  timestamp: string;
  children: ReactNode;
}

export function LifecycleRecordCard({ status, variant, timestamp, children }: LifecycleRecordCardProps) {
  return (
    <div className="card-base flex flex-col gap-3 p-4">
      <div className="flex-between gap-4">
        <Badge variant={variant}>{status}</Badge>
        <span className="text-xs text-muted-foreground">{formatDateTime(timestamp)}</span>
      </div>
      {children}
    </div>
  );
}
