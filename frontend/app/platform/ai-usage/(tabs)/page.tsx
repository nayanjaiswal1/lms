import type { Metadata } from "next";

import Link from "next/link";

import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { JobsTable } from "@/app/platform/jobs/jobs-table";
import { fetchAdminJobs } from "@/lib/jobs/admin-server";
import { JOBS_PAGE_SIZE, jobsToPage } from "@/lib/jobs/jobs-page";
import { AI_USAGE_DEFAULT_DAYS, AI_USAGE_RANGE_OPTIONS, formatCount, formatUsd, type AiUsageReport } from "@/lib/platform-ai-usage";
import { apiGet } from "@/lib/server/api";
import { isCurrentUserPlatformOwner, requirePlatformStaff } from "@/lib/server/auth";
import ROUTES from "@/lib/routes";
import { formatDate } from "@/lib/tickets/format";
import { RangeFilter } from "../range-filter";
import { SliceTable } from "../slice-table";

const AI_JOB_HANDLER = "llm.task";
const DEAD_AI_JOBS = { handler: AI_JOB_HANDLER, status: "dead" };

export const metadata: Metadata = { title: "AI usage · Platform" };
export const dynamic = "force-dynamic";

export default async function PlatformAiUsagePage({ searchParams }: { searchParams: Promise<{ days?: string }> }) {
  await requirePlatformStaff();
  const sp = await searchParams;
  const days = AI_USAGE_RANGE_OPTIONS.find((o) => o.value === sp.days)?.value ?? AI_USAGE_DEFAULT_DAYS;
  const owner = await isCurrentUserPlatformOwner();
  const [report, deadJobs] = await Promise.all([
    apiGet<AiUsageReport>(`/api/admin/platform/ai-usage?days=${days}`),
    owner ? fetchAdminJobs({ ...DEAD_AI_JOBS, limit: JOBS_PAGE_SIZE }) : null,
  ]);
  const t = report.totals;

  return (
    <>
      <RangeFilter />
      {report.series.length === 0 ? (
        <div className="empty-state mt-6">
          <p className="text-muted-foreground">No AI calls in this range.</p>
        </div>
      ) : (
        <>
          <div className="grid-stats mt-6">
            <Tile label="Estimated cost" value={formatUsd(t.cost_micros)} />
            <Tile label="Calls" sub={`${formatCount(t.failures)} failed · ${t.avg_latency_ms} ms avg`} value={formatCount(t.calls)} />
            <Tile label="Tokens in / out" value={`${formatCount(t.input_tokens)} / ${formatCount(t.output_tokens)}`} />
            <Tile label="Stopped by limits" sub={`${formatCount(t.quota_hits)} user quota · ${formatCount(t.budget_hits)} org budget`} value={formatCount(t.quota_hits + t.budget_hits)} />
          </div>

          <section className="mt-8">
            <h2 className="section-title">By model</h2>
            <div className="mt-3">
              <SliceTable label="Model" rows={report.by_model} />
            </div>
          </section>

          <section className="mt-8">
            <h2 className="section-title">By feature</h2>
            <div className="mt-3">
              <SliceTable label="Feature" rows={report.by_feature} />
            </div>
          </section>

          <section className="mt-8">
            <h2 className="section-title">By day (UTC)</h2>
            <div className="mt-3">
              <ResponsiveTable>
                <table className="w-full text-sm">
                  <thead>
                    <tr className="whitespace-nowrap border-b border-border text-left text-muted-foreground">
                      <th className="pb-2 pr-6 font-medium">Day</th>
                      <th className="pb-2 pr-6 text-right font-medium">Calls</th>
                      <th className="pb-2 pr-6 text-right font-medium">Failed</th>
                      <th className="pb-2 pr-6 text-right font-medium">User quota hits</th>
                      <th className="pb-2 pr-6 text-right font-medium">Org budget hits</th>
                      <th className="pb-2 text-right font-medium">Cost</th>
                    </tr>
                  </thead>
                  <tbody>
                    {report.series.map((d) => (
                      <tr className="whitespace-nowrap border-b border-border last:border-0" key={d.day}>
                        <td className="py-3 pr-6">{formatDate(d.day)}</td>
                        <td className="py-3 pr-6 text-right tabular-nums">{formatCount(d.calls)}</td>
                        <td className="py-3 pr-6 text-right tabular-nums">{formatCount(d.failures)}</td>
                        <td className="py-3 pr-6 text-right tabular-nums">{formatCount(d.quota_hits)}</td>
                        <td className="py-3 pr-6 text-right tabular-nums">{formatCount(d.budget_hits)}</td>
                        <td className="py-3 text-right font-medium tabular-nums">{formatUsd(d.cost_micros)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </ResponsiveTable>
            </div>
          </section>
        </>
      )}

      {deadJobs && deadJobs.jobs.length > 0 && (
        <section className="mt-8">
          <div className="flex flex-wrap items-baseline justify-between gap-2">
            <h2 className="section-title">Dead AI jobs</h2>
            <Link
              className="text-sm text-muted-foreground hover:text-foreground hover:underline"
              href={`${ROUTES.PLATFORM_JOBS}?${new URLSearchParams(DEAD_AI_JOBS).toString()}`}
            >
              Open in Jobs
            </Link>
          </div>
          <p className="mt-1 text-sm text-muted-foreground">
            Background AI jobs that used up their retries, with the last error. Fix the cause, then retry them.
          </p>
          <div className="mt-3">
            <JobsTable canManage currentParams={DEAD_AI_JOBS} page={jobsToPage(deadJobs)} />
          </div>
        </section>
      )}
    </>
  );
}

function Tile({ label, value, sub }: { label: string; value: string; sub?: string }) {
  return (
    <div className="card-base p-4">
      <p className="text-xs text-muted-foreground">{label}</p>
      <p className="mt-1 text-xl font-semibold tabular-nums">{value}</p>
      {sub && <p className="mt-1 text-xs text-muted-foreground">{sub}</p>}
    </div>
  );
}
