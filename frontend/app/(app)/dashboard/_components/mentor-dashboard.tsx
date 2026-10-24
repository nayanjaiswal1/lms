import Link from "next/link";
import { AlertTriangle, GraduationCap, LifeBuoy, Users } from "lucide-react";
import { Suspense } from "react";

import { Button } from "@/components/ui/button";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { getBatchProgress, getMyBatches } from "@/lib/server/batches";
import { getTicketQueue } from "@/lib/server/tickets";
import { GradingQueue } from "./grading-queue";
import { DashboardEmptyState } from "./empty-state";
import { DashboardHero } from "./dashboard-hero";
import { DashboardSectionHeader } from "./section-header";
import { ListSkeleton, StatTiles, StatTilesSkeleton } from "./stat-tiles";
import type { StatTileData } from "./stat-tiles";

const BATCH_LIMIT = 6;

async function loadBatches() {
  return (await getMyBatches()).slice(0, BATCH_LIMIT);
}

async function Overview({ canTickets }: { canTickets: boolean }) {
  const batches = await loadBatches();
  const [tickets, progress] = await Promise.all([
    canTickets ? getTicketQueue("mentorship", { status: "open" }).catch(() => null) : null,
    Promise.all(batches.map((b) => getBatchProgress(b.id).catch(() => []))),
  ]);
  const atRisk = progress.flat().filter((m) => m.status !== "on_track").length;
  const tiles: StatTileData[] = [
    { label: "Batches", value: batches.length, icon: GraduationCap, href: ROUTES.BATCHES },
    { label: "Students", value: batches.reduce((n, b) => n + b.member_count, 0), icon: Users },
    { label: "Needing attention", value: atRisk, icon: AlertTriangle, attention: atRisk > 0, hint: "Behind or inactive" },
  ];
  if (tickets) tiles.push({ label: "Open tickets", value: tickets.length, icon: LifeBuoy, attention: tickets.length > 0, href: ROUTES.MENTORING });
  return <StatTiles tiles={tiles} />;
}

async function BatchList() {
  const batches = await loadBatches();
  if (batches.length === 0) {
    return <DashboardEmptyState icon={Users} message="You have no batches yet." />;
  }
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      {batches.map((b) => (
        <Link className="card-base card-interactive flex min-w-0 flex-col gap-2 p-4" href={ROUTES.batch(b.id)} key={b.id}>
          <span className="truncate font-medium">{b.name}</span>
          <span className="text-sm text-muted-foreground">{b.member_count} students · {b.status}</span>
        </Link>
      ))}
    </div>
  );
}

export function MentorDashboard({ firstName, perms }: { firstName: string; perms: readonly string[] }) {
  const canTickets = perms.includes(PERMISSIONS.MENTORING.VIEW_TICKETS);
  const canGrade = perms.includes(PERMISSIONS.ASSESSMENTS.VIEW_RESULTS);
  return (
    <main className="page-container">
      <DashboardHero firstName={firstName} roleLabel="Mentor" subtitle="Your batches and mentees.">
        <Button asChild size="sm"><Link href={ROUTES.MENTORING}>Open mentoring</Link></Button>
      </DashboardHero>
      <div className="flex flex-col gap-8">
        <Suspense fallback={<StatTilesSkeleton />}>
          <Overview canTickets={canTickets} />
        </Suspense>
        <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
          <section className={canGrade ? "lg:col-span-2" : "lg:col-span-3"}>
            <DashboardSectionHeader link={{ href: ROUTES.BATCHES, label: "All batches" }} title="Your batches" />
            <Suspense fallback={<ListSkeleton />}>
              <BatchList />
            </Suspense>
          </section>
          {canGrade && (
            <section className="lg:col-span-1">
              <DashboardSectionHeader title="Awaiting review" />
              <Suspense fallback={<ListSkeleton />}>
                <GradingQueue />
              </Suspense>
            </section>
          )}
        </div>
      </div>
    </main>
  );
}
