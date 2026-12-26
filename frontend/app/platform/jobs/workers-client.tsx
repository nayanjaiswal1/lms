"use client";

import { useState, useEffect } from "react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import type { WorkerHealthResponse } from "@/lib/jobs/admin-server";
import { apiFetch } from "@/lib/client/api";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";

interface Props {
  initialData: WorkerHealthResponse;
}

function relativeTime(iso: string): string {
  const diffMs = Date.now() - new Date(iso).getTime();
  const secs = Math.floor(diffMs / 1000);
  if (secs < 60) return `${secs}s ago`;
  const mins = Math.floor(secs / 60);
  if (mins < 60) return `${mins}m ago`;
  return `${Math.floor(mins / 60)}h ago`;
}

export function WorkersClient({ initialData }: Props) {
  const [data, setData] = useState<WorkerHealthResponse>(initialData);

   
  useEffect(() => {
    const id = setInterval(async () => {
      const data = await apiFetch<WorkerHealthResponse>("/admin/jobs/workers");
      if (data) setData(data);
    }, 15_000);
    return () => clearInterval(id);
  }, []);

  return (
    <div>
      <div className="mb-1 flex flex-wrap items-center gap-3">
        <h2 className="section-title">Worker health</h2>
        <span className="flex items-center gap-1.5 text-xs text-muted-foreground">
          <span aria-hidden className="h-1.5 w-1.5 shrink-0 animate-pulse rounded-full bg-success" />
          {data.workers.length} worker{data.workers.length !== 1 ? "s" : ""} active
        </span>
      </div>
      <p className="mb-4 text-sm text-muted-foreground">Live view of all job worker instances. Updates every 15 seconds.</p>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-start text-muted-foreground">
              <th className="w-full pt-3 pb-2 ps-4 pe-6 font-medium">Instance ID</th>
              <th className="pt-3 pb-2 pe-6 font-medium">Slots</th>
              <th className="pt-3 pb-2 pe-6 font-medium">Last seen</th>
              <th className="pt-3 pb-2 pe-4 font-medium">Role</th>
            </tr>
          </thead>
          <tbody>
            {data.workers.map((worker) => {
              const pct =
                worker.slots_total > 0
                  ? Math.round((worker.slots_busy / worker.slots_total) * 100)
                  : 0;
              const isLeader = worker.instance_id === data.leader;

              return (
                <tr className="whitespace-nowrap border-b border-border last:border-0" key={worker.instance_id}>
                  <td className="py-3 ps-4 pe-6 sm:max-w-0">
                    <span className="block min-w-0 truncate font-mono text-xs" title={worker.instance_id}>
                      {worker.instance_id}
                    </span>
                  </td>
                  <td className="py-3 pe-6">
                    {/* eslint-disable-next-line no-restricted-syntax -- table column minimum width constraint is intentional */}
                    <div className="flex items-center gap-2 min-w-[120px]">
                      <div className="progress-track flex-1">
                        { }
                        <div
                          className="progress-fill"
                          style={{ "--progress": `${pct}%` } as React.CSSProperties}
                        />
                      </div>
                      <span className="text-muted-foreground text-xs shrink-0">
                        {worker.slots_busy}/{worker.slots_total}
                      </span>
                    </div>
                  </td>
                  <td suppressHydrationWarning className="py-3 pe-6 text-muted-foreground">
                    {relativeTime(worker.last_seen)}
                  </td>
                  <td className="py-3 pe-4">
                    {isLeader ? (
                      <Badge className="gap-1" variant="default">
                        <span aria-hidden>★</span> Leader
                      </Badge>
                    ) : (
                      <span className="text-muted-foreground text-xs">Worker</span>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </ResponsiveTable>

    </div>
  );
}
