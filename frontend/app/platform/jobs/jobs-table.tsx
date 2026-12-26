"use client";

import Link from "next/link";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cn } from "@/lib/utils";
import {
  forceRetryJobAction,
  cancelJobAction,
  loadMoreAdminJobsAction,
} from "@/app/platform/jobs/actions";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { useInfinitePage } from "@/lib/use-infinite-page";
import ROUTES from "@/lib/routes";
import type { Job, JobStatus } from "@/lib/jobs/types";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";

const STATUS_VARIANT: Record<
  JobStatus,
  "default" | "secondary" | "destructive" | "outline"
> = {
  pending:   "outline",
  queued:    "secondary",
  running:   "default",
  success:   "secondary",
  failed:    "destructive",
  dead:      "destructive",
  cancelled: "outline",
};

const PRIORITY_LABEL: Record<number, string> = {
  1: "Critical",
  2: "High",
  3: "Normal",
  4: "Low",
  5: "Background",
};

const ALL_STATUSES: JobStatus[] = [
  "pending", "queued", "running", "success", "failed", "dead", "cancelled",
];

function fmt(iso: string): string {
  return new Date(iso).toLocaleString(undefined, {
    month:  "short",
    day:    "numeric",
    hour:   "2-digit",
    minute: "2-digit",
  });
}

interface FilterParams {
  org_id?: string;
  status?: string;
  handler?: string;
}

interface Props {
  page: Page<Job>;
  canManage: boolean;
  currentParams: FilterParams;
}

function StatusFilterPills({ current, orgId, handler }: {
  current?: string;
  orgId?: string;
  handler?: string;
}) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="text-xs text-muted-foreground shrink-0">Status:</span>
      {ALL_STATUSES.map((s) => {
        const isActive = current === s;
        const p = new URLSearchParams();
        if (orgId) p.set("org_id", orgId);
        if (handler) p.set("handler", handler);
        if (!isActive) p.set("status", s);
        return (
          <Link
            aria-current={isActive ? "true" : undefined}
            className={cn(
              "text-xs px-2 py-0.5 rounded border transition-colors",
              isActive
                ? "bg-primary text-primary-foreground border-primary"
                : "border-border text-muted-foreground hover:border-primary/40 hover:text-foreground",
            )}
            href={`${ROUTES.PLATFORM_JOBS}?${p.toString()}`}
            key={s}
          >
            {s}
          </Link>
        );
      })}
    </div>
  );
}

export function JobsTable({ page, canManage, currentParams }: Props) {
  const { items: jobs, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) =>
    loadMoreAdminJobsAction(currentParams, cursor),
  );

  return (
    <>
      <StatusFilterPills
        current={currentParams.status}
        handler={currentParams.handler}
        orgId={currentParams.org_id}
      />

      {jobs.length === 0 ? (
        <div className="empty-state mt-6">
          <p className="text-muted-foreground">No jobs match the current filters.</p>
        </div>
      ) : (
        <ResponsiveTable className="mt-4">
          <table className="w-full text-sm">
            <thead>
              <tr className="whitespace-nowrap border-b border-border text-start text-muted-foreground">
                <th className="pb-2 pe-6 font-medium">Handler</th>
                <th className="pb-2 pe-4 font-medium">Org</th>
                <th className="pb-2 pe-4 font-medium">Status</th>
                <th className="pb-2 pe-4 font-medium">Priority</th>
                <th className="pb-2 pe-4 font-medium">Created</th>
                {canManage && <th className="pb-2 font-medium">Actions</th>}
              </tr>
            </thead>
            <tbody>
              {jobs.map((job) => (
                <tr className="whitespace-nowrap border-b border-border last:border-0 hover:bg-muted/30 transition-colors" key={job.id}>
                  <td className="py-3 pe-6">
                    <Link
                      className="font-mono text-xs hover:text-primary hover:underline"
                      href={ROUTES.platformJob(job.id)}
                    >
                      {job.handler}
                    </Link>
                    {typeof job.payload?.task === "string" && (
                      <span className="ms-2 text-xs text-muted-foreground">{job.payload.task}</span>
                    )}
                    {(job.status === "failed" || job.status === "dead") && job.last_error && (
                      <p className="mt-1 max-w-md truncate font-mono text-xs text-destructive" title={job.last_error}>
                        {job.last_error}
                      </p>
                    )}
                  </td>
                  <td className="py-3 pe-4 text-muted-foreground">
                    {job.org_id ? (
                      <Link
                        className="hover:underline"
                        href={`${ROUTES.PLATFORM_JOBS}?org_id=${encodeURIComponent(job.org_id)}`}
                      >
                        {job.org_id.slice(0, 8)}…
                      </Link>
                    ) : (
                      <span className="text-muted-foreground">—</span>
                    )}
                  </td>
                  <td className="py-3 pe-4">
                    <Badge variant={STATUS_VARIANT[job.status]}>{job.status}</Badge>
                  </td>
                  <td className="py-3 pe-4 text-muted-foreground">
                    {PRIORITY_LABEL[job.priority] ?? job.priority}
                  </td>
                  <td className="py-3 pe-4 text-muted-foreground">
                    {fmt(job.created_at)}
                  </td>
                  {canManage && (
                    <td className="py-3">
                      <div className="flex items-center gap-1">
                        {(job.status === "failed" || job.status === "dead") && (
                          <form action={forceRetryJobAction.bind(null, job.id)}>
                            <Button className="h-7 px-2" size="sm" type="submit" variant="ghost">
                              Retry
                            </Button>
                          </form>
                        )}
                        {(job.status === "pending" || job.status === "queued") && (
                          <form action={cancelJobAction.bind(null, job.id)}>
                            <Button
                              className="h-7 px-2 text-destructive hover:text-destructive"
                              size="sm"
                              type="submit"
                              variant="ghost"
                            >
                              Cancel
                            </Button>
                          </form>
                        )}
                      </div>
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}

      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
