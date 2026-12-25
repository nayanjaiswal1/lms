"use client";

import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { cancelJobAction, loadMoreOrgJobsAction, retryJobAction } from "@/app/(app)/org/settings/jobs/[id]/actions";
import type { Job, JobStatus, JobPriority } from "@/lib/jobs/types";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { cn } from "@/lib/utils";

function statusBadgeClass(status: JobStatus): string {
  switch (status) {
    case "running":   return "bg-primary/10 text-primary";
    case "failed":
    case "dead":      return "bg-destructive/10 text-destructive";
    case "success":   return "bg-success/10 text-success";
    case "cancelled": return "bg-muted text-muted-foreground line-through";
    default:          return "bg-muted text-muted-foreground";
  }
}

function priorityBadgeClass(priority: JobPriority): string {
  switch (priority) {
    case 1: return "bg-destructive/20 text-destructive";
    case 2: return "bg-warning/10 text-warning";
    case 3: return "bg-muted text-muted-foreground";
    case 4: return "bg-muted/50 text-muted-foreground";
    case 5: return "bg-muted/30 text-muted-foreground";
  }
}

const PRIORITY_LABELS: Record<JobPriority, string> = {
  1: "Critical",
  2: "High",
  3: "Normal",
  4: "Low",
  5: "Background",
};

function formatRelativeTime(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  const seconds = Math.floor(diff / 1000);
  if (seconds < 60) return `${seconds}s ago`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  return `${Math.floor(hours / 24)}d ago`;
}

function formatDuration(ms: number | null): string {
  if (ms === null) return "—";
  if (ms < 1000) return `${ms}ms`;
  return `${(ms / 1000).toFixed(1)}s`;
}

function JobRow({ job, orgId }: { job: Job; orgId: string }) {
  const canCancel = job.status === "pending" || job.status === "queued";
  const canRetry = job.status === "failed" || job.status === "dead";

  return (
    <tr className="whitespace-nowrap border-b border-border last:border-0 hover:bg-muted/40 transition-colors duration-[--duration-fast]">
      <td className="py-3 px-4">
        <Link
          className="font-mono text-sm text-foreground hover:text-primary transition-colors duration-[--duration-fast] break-all"
          href={`/org/settings/jobs/${job.id}`}
        >
          {job.handler}
        </Link>
        {job.job_type === "cron" && job.schedule && (
          <p className="text-xs text-muted-foreground mt-0.5">{job.schedule}</p>
        )}
      </td>
      <td className="py-3 px-4">
        <span
          className={cn(
            "inline-flex items-center px-2 py-0.5 rounded-sm text-xs font-medium",
            statusBadgeClass(job.status),
          )}
        >
          {job.status}
        </span>
      </td>
      <td className="py-3 px-4">
        <span
          className={cn(
            "inline-flex items-center px-2 py-0.5 rounded-sm text-xs font-medium",
            priorityBadgeClass(job.priority),
          )}
        >
          {PRIORITY_LABELS[job.priority]}
        </span>
      </td>
      <td className="py-3 px-4 text-sm text-muted-foreground whitespace-nowrap">
        {formatRelativeTime(job.created_at)}
      </td>
      <td className="py-3 px-4 text-sm text-muted-foreground whitespace-nowrap">
        {formatDuration(job.last_duration_ms)}
      </td>
      <td className="py-3 px-4">
        <div className="flex items-center gap-2">
          {canCancel && (
            <form action={cancelJobAction.bind(null, orgId, job.id)}>
              <Button aria-label={`Cancel job ${job.handler}`} size="sm" type="submit" variant="outline">
                Cancel
              </Button>
            </form>
          )}
          {canRetry && (
            <form action={retryJobAction.bind(null, orgId, job.id)}>
              <Button aria-label={`Retry job ${job.handler}`} size="sm" type="submit" variant="outline">
                Retry
              </Button>
            </form>
          )}
          {!canCancel && !canRetry && (
            <span className="text-xs text-muted-foreground">—</span>
          )}
        </div>
      </td>
    </tr>
  );
}

interface OrgJobsTableProps {
  orgId: string;
  page: Page<Job>;
  filter: { status?: string; handler?: string };
}

export function OrgJobsTable({ orgId, page, filter }: OrgJobsTableProps) {
  const { items: jobs, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) =>
    loadMoreOrgJobsAction(orgId, filter, cursor),
  );

  return (
    <>
      <ResponsiveTable>
        <table className="w-full text-start">
          <thead>
            <tr className="whitespace-nowrap border-b border-border">
              <th className="pb-3 px-4 text-xs font-semibold text-muted-foreground uppercase tracking-wider">Handler</th>
              <th className="pb-3 px-4 text-xs font-semibold text-muted-foreground uppercase tracking-wider">Status</th>
              <th className="pb-3 px-4 text-xs font-semibold text-muted-foreground uppercase tracking-wider">Priority</th>
              <th className="pb-3 px-4 text-xs font-semibold text-muted-foreground uppercase tracking-wider">Created</th>
              <th className="pb-3 px-4 text-xs font-semibold text-muted-foreground uppercase tracking-wider">Duration</th>
              <th className="pb-3 px-4 text-xs font-semibold text-muted-foreground uppercase tracking-wider">Actions</th>
            </tr>
          </thead>
          <tbody>
            {jobs.map((job) => (
              <JobRow job={job} key={job.id} orgId={orgId} />
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
