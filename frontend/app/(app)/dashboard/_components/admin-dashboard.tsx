import Link from "next/link";
import { ArrowRight, Cpu, FlaskConical, Flag, MailPlus, Users } from "lucide-react";
import { Suspense } from "react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { getOrgMembersAll } from "@/lib/server/groups";
import { getCurrentOrgId } from "@/lib/server/claims";
import { getOrgInvites } from "@/lib/orgs/server";
import { countPendingInvites } from "@/lib/orgs/pending-invites";
import { getContentReportCounts } from "@/lib/server/content-reports";
import { getLabUsage } from "@/lib/server/lab-usage";
import { containerHours } from "@/lib/labs/usage-format";
import { DashboardHero } from "./dashboard-hero";
import { DashboardSectionHeader } from "./section-header";
import { StatTiles, StatTilesSkeleton } from "./stat-tiles";
import type { StatTileData } from "./stat-tiles";

const ROLE_LABEL: Record<string, string> = {
  owner: "Owners",
  admin: "Admins",
  instructor: "Instructors",
  mentor: "Mentors",
  learner: "Learners",
};
const LAB_WINDOW_DAYS = 30;
const LAB_STUDENT_LIMIT = 50;

// One KPI row; each tile is fetched in parallel and silently dropped when its
// backend call fails or the caller lacks the permission.
async function OrgStats({ orgId, canOrg, canModerate }: { orgId: string; canOrg: boolean; canModerate: boolean }) {
  const [members, invites, reports, labs] = await Promise.all([
    getOrgMembersAll(orgId).catch(() => null),
    getOrgInvites(orgId).catch(() => null),
    canModerate ? getContentReportCounts().catch(() => null) : null,
    canOrg ? getLabUsage(LAB_WINDOW_DAYS, LAB_STUDENT_LIMIT).catch(() => null) : null,
  ]);
  const tiles: StatTileData[] = [];
  if (members) tiles.push({ label: "Members", value: members.length, icon: Users, href: ROUTES.USERS });
  if (invites) {
    const n = countPendingInvites(invites.invites);
    tiles.push({ label: "Pending invites", value: `${n}${invites.next_cursor ? "+" : ""}`, icon: MailPlus, href: ROUTES.ORG_SETTINGS_INVITES });
  }
  if (reports) {
    tiles.push({ label: "Open reports", value: reports.open, icon: Flag, attention: reports.open > 0, href: ROUTES.ADMIN_CONTENT_REPORTS });
  }
  if (labs) {
    tiles.push(
      { label: "Lab sessions", value: labs.org.total_sessions, icon: FlaskConical, hint: `Last ${labs.window_days} days`, href: ROUTES.ADMIN_LABS_USAGE },
      { label: "Compute hours", value: containerHours(labs.org.total_container_seconds), icon: Cpu, hint: `Last ${labs.window_days} days`, href: ROUTES.ADMIN_LABS_USAGE },
    );
  }
  return <StatTiles tiles={tiles} />;
}

async function RoleBreakdown({ orgId }: { orgId: string }) {
  const members = await getOrgMembersAll(orgId).catch(() => null);
  if (!members) return null;
  const byRole = new Map<string, number>();
  for (const m of members) byRole.set(m.role, (byRole.get(m.role) ?? 0) + 1);
  return (
    <ul className="card-base flex flex-col divide-y divide-border p-0">
      {[...byRole].map(([role, n]) => (
        <li className="flex-between px-4 py-3 text-sm" key={role}>
          <span className="text-muted-foreground">{ROLE_LABEL[role] ?? role}</span>
          <span className="font-semibold tabular-nums">{n}</span>
        </li>
      ))}
    </ul>
  );
}

export async function AdminDashboard({ firstName, perms }: { firstName: string; perms: readonly string[] }) {
  const orgId = await getCurrentOrgId();
  const can = (code: string) => perms.includes(code);
  const canOrg = can(PERMISSIONS.ADMIN.MANAGE_ORG);
  const canModerate = can(PERMISSIONS.MODERATION.MANAGE);
  const links = [
    { href: ROUTES.USERS, label: "Users", show: true },
    { href: ROUTES.ADMIN_RBAC_ROLES, label: "Roles & permissions", show: can(PERMISSIONS.ADMIN.MANAGE_ROLES) },
    { href: ROUTES.ORG_SETTINGS, label: "Org settings", show: true },
    { href: ROUTES.ADMIN_CONTENT_REPORTS, label: "Content reports", show: canModerate },
    { href: ROUTES.ADMIN_LABS_USAGE, label: "Lab usage", show: true },
  ].filter((l) => l.show);
  return (
    <main className="page-container">
      <DashboardHero firstName={firstName} roleLabel="Admin" subtitle="Organization overview.">
        <Button asChild size="sm"><Link href={ROUTES.ORG_SETTINGS_INVITES}>Invite people</Link></Button>
      </DashboardHero>
      {orgId && (
        <div className="flex flex-col gap-8">
          <Suspense fallback={<StatTilesSkeleton />}>
            <OrgStats canModerate={canModerate} canOrg={canOrg} orgId={orgId} />
          </Suspense>
          <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
            <section className="lg:col-span-2">
              <DashboardSectionHeader link={{ href: ROUTES.USERS, label: "Manage" }} title="Members by role" />
              <Suspense fallback={<Skeleton className="h-48" />}>
                <RoleBreakdown orgId={orgId} />
              </Suspense>
            </section>
            <section className="lg:col-span-1">
              <DashboardSectionHeader title="Manage" />
              <ul className="card-base flex flex-col divide-y divide-border p-0">
                {links.map((l) => (
                  <li key={l.href}>
                    <Link className="flex-between px-4 py-3 text-sm hover:text-primary" href={l.href}>
                      {l.label} <ArrowRight aria-hidden className="h-3.5 w-3.5" />
                    </Link>
                  </li>
                ))}
              </ul>
            </section>
          </div>
        </div>
      )}
    </main>
  );
}
