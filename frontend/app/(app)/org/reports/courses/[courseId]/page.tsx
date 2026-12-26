import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";

import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { funnelPercent } from "@/lib/orgs/reports";
import { getCourseFunnel } from "@/lib/orgs/server";
import ROUTES from "@/lib/routes";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Course funnel · Learner reports",
};

export default async function CourseFunnelPage({ params }: { params: Promise<{ courseId: string }> }) {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.VIEW_REPORTS)) permissionDenied();

  const { courseId } = await params;
  const funnel = await getCourseFunnel(courseId).catch(() => null);
  if (!funnel) notFound();

  const stages = [
    { key: "enrolled", label: "Enrolled", count: funnel.enrolled },
    { key: "started", label: "Started", count: funnel.started },
    ...funnel.modules.map((m) => ({ key: m.module_id, label: m.title, count: m.completed })),
    { key: "completed", label: "Completed course", count: funnel.completed },
  ];

  return (
    <div className="page-container space-y-6">
      <PageHeader
        description="How many of your enrolled learners reach each step of this course."
        title={funnel.title}
      >
        <Button asChild variant="outline">
          <Link href={ROUTES.ORG_REPORTS}>Back to learners</Link>
        </Button>
      </PageHeader>

      {funnel.enrolled === 0 ? (
        <div className="empty-state py-12">
          <p className="text-sm text-muted-foreground">No learners in your organization are enrolled yet.</p>
        </div>
      ) : (
        <ol className="card-base flex flex-col gap-4">
          {stages.map((s) => {
            const pct = funnelPercent(s.count, funnel.enrolled);
            return (
              <li className="flex flex-col gap-2" key={s.key}>
                <div className="flex-between gap-4 text-sm">
                  <span className="min-w-0 truncate font-medium text-foreground">{s.label}</span>
                  <span className="shrink-0 tabular-nums text-muted-foreground">
                    {s.count} of {funnel.enrolled} · {pct}%
                  </span>
                </div>
                <div aria-hidden className="progress-track">
                  <div className="progress-fill" style={{ ["--progress" as string]: `${pct}%` }} />
                </div>
              </li>
            );
          })}
        </ol>
      )}
    </div>
  );
}
