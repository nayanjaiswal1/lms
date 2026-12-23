import type { Metadata } from "next";
import { Activity, Briefcase, Building2, DatabaseBackup, FlaskConical, GitPullRequest, LifeBuoy, ShieldCheck, UserPlus, Users, Flag } from "lucide-react";

import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { StatCard } from "@nayanjaiswal1/kit/ui/stat-card";
import { formatMoney } from "@nayanjaiswal1/kit/lib/money";
import ROUTES from "@/lib/routes";
import { getLabEconomics } from "@/lib/server/lab-economics";
import { getPlatformOverview } from "@/lib/server/platform-overview";

export const metadata: Metadata = { title: "Platform overview" };

const count = (n: number) => n.toLocaleString("en-IN");
const rupees = (paise: number) => formatMoney(paise, "INR", "en-IN");

function ago(iso: string | null): string {
  if (!iso) return "never";
  const hours = Math.max(0, Math.floor((Date.now() - new Date(iso).getTime()) / 3_600_000));
  if (hours < 1) return "under 1h ago";
  if (hours < 48) return `${hours}h ago`;
  return `${Math.floor(hours / 24)}d ago`;
}

export default async function PlatformOverviewPage() {
  const [o, labs] = await Promise.all([getPlatformOverview(), getLabEconomics()]);
  const { queues: q, growth: g, ops } = o;

  return (
    <div className="page-container">
      <PageHeader description="What is waiting for platform staff, and how the platform is doing across every org." title="Platform overview" />

      <h2 className="mt-6 text-sm font-semibold text-muted-foreground">Waiting for staff</h2>
      <div className="mt-2 grid-stats">
        <StatCard highlighted={q.open_tickets > 0} href={ROUTES.PLATFORM_QUEUE_TICKETS} icon={LifeBuoy} label="Open tickets" unit="support, all orgs" value={count(q.open_tickets)} />
        <StatCard highlighted={q.open_content_reports > 0} href={ROUTES.PLATFORM_QUEUE_REPORTS} icon={Flag} label="Content reports" unit="pending or in review" value={count(q.open_content_reports)} />
        <StatCard highlighted={q.pending_access_requests > 0} href={ROUTES.PLATFORM_ACCESS_REQUESTS} icon={UserPlus} label="Access requests" unit="pending" value={count(q.pending_access_requests)} />
        <StatCard highlighted={q.pending_change_requests > 0} href={ROUTES.PLATFORM_CHANGE_REQUESTS} icon={GitPullRequest} label="Change requests" unit="pending" value={count(q.pending_change_requests)} />
      </div>

      <h2 className="mt-8 text-sm font-semibold text-muted-foreground">Growth</h2>
      <div className="mt-2 grid-stats">
        <StatCard icon={Users} label="Signups" unit={`last 7 days · ${count(g.signups_30d)} in 30`} value={count(g.signups_7d)} />
        <StatCard icon={Activity} label="Active users" unit={`any role, every org · last 7 days · ${count(g.active_users_1d)} today · ${count(g.active_users_30d)} in 30`} value={count(g.active_users_7d)} />
        <StatCard icon={Building2} label="Active orgs" unit="status active" value={count(g.active_orgs)} />
        <StatCard
          href={ROUTES.PLATFORM_LAB_ECONOMICS}
          icon={FlaskConical}
          label="Lab spend"
          unit={labs.host_monthly_cost_paise > 0 ? `host cost, ${count(Math.round(labs.lab_hours))} lab-hours in ${labs.window_days} days` : "host cost not set yet"}
          value={labs.host_monthly_cost_paise > 0 ? rupees(labs.host_monthly_cost_paise) : "—"}
        />
      </div>

      {ops && (
        <>
          <h2 className="mt-8 text-sm font-semibold text-muted-foreground">Operations</h2>
          <div className="mt-2 grid-stats">
            <StatCard highlighted={ops.failed_jobs_24h > 0} href={`${ROUTES.PLATFORM_JOBS}?status=dead`} icon={Briefcase} label="Failed or dead jobs" unit="last 24 hours, all organizations" value={count(ops.failed_jobs_24h)} />
            <StatCard icon={DatabaseBackup} label="Last backup" unit={ops.last_backup_at ? new Date(ops.last_backup_at).toISOString().slice(0, 16).replace("T", " ") + " UTC" : "no successful run recorded"} value={ago(ops.last_backup_at)} />
            <StatCard icon={ShieldCheck} label="Last restore drill" unit={ops.last_restore_drill_at ? new Date(ops.last_restore_drill_at).toISOString().slice(0, 16).replace("T", " ") + " UTC" : "no successful run recorded"} value={ago(ops.last_restore_drill_at)} />
          </div>
        </>
      )}
    </div>
  );
}
