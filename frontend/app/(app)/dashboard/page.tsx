import type { Metadata } from "next";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import { availablePersonas, resolvePersona } from "@/lib/auth/personas";
import ROUTES from "@/lib/routes";
import { getCurrentUser } from "@/lib/server/auth";
import { getI18n } from "@/lib/server/i18n";
import { getMyPermissions } from "@/lib/server/permissions";
import { isTutorOrg } from "@/lib/tutor/server";
import { AdminDashboard } from "./_components/admin-dashboard";
import { LearnerDashboard, LearnerSections } from "./_components/learner-dashboard";
import { MentorDashboard } from "./_components/mentor-dashboard";
import { TeachDashboard } from "./_components/teach-dashboard";

export async function generateMetadata(): Promise<Metadata> {
  const { t } = await getI18n();
  return { title: t("Dashboard"), description: t("Your MindForge dashboard.") };
}

const PERSONA_COOKIE = "mf_persona";

interface DashboardPageProps {
  searchParams: Promise<{ scope?: string; scope_id?: string }>;
}

export default async function DashboardPage({ searchParams }: DashboardPageProps) {
  const [user, params, perms, store, { t }] = await Promise.all([
    getCurrentUser(),
    searchParams,
    getMyPermissions(),
    cookies(),
    getI18n(),
  ]);
  if (!user) redirect(ROUTES.LOGIN);
  if (await isTutorOrg()) redirect(ROUTES.MY_CLASSES);

  const firstName = user.name.trim().split(" ")[0] || user.email;
  const persona = resolvePersona(perms, store.get(PERSONA_COOKIE)?.value);

  const learning = availablePersonas(perms).includes("learn") ? (
    <section aria-labelledby="dashboard-learning" className="page-container mt-4 border-t border-border pt-8">
      <h2 className="section-title mb-6" id="dashboard-learning">{t("Your learning")}</h2>
      <LearnerSections scope={params.scope} scopeId={params.scope_id} userId={user.id} />
    </section>
  ) : null;

  switch (persona) {
    case "admin":
      return <><AdminDashboard firstName={firstName} perms={perms} />{learning}</>;
    case "teach":
      return <><TeachDashboard firstName={firstName} perms={perms} />{learning}</>;
    case "mentor":
      return <><MentorDashboard firstName={firstName} perms={perms} userId={user.id} />{learning}</>;
    case "support":
      return redirect(ROUTES.SUPPORT_QUEUE);
    default:
      return (
        <LearnerDashboard
          coursesOnly={persona === "viewer"}
          firstName={firstName}
          scope={params.scope}
          scopeId={params.scope_id}
          userId={user.id}
        />
      );
  }
}
